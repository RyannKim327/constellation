package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/RyannKim327/constellation/schema"
)

const constellationImportPath = "github.com/RyannKim327/constellation"

type discoveredModel struct {
	model schema.Model
	file  string
	pos   token.Pos
	pkg   string
}

type projectInfo struct {
	Database string
	Models   []schema.Model
	SQLFiles []string
}

type parsedFile struct {
	path string
	file *ast.File
}

// discoverProject reads the app's Go source with go/ast. It never executes main,
// so the server is not started while migrating.
func discoverProject(root, sqlDir string) (projectInfo, error) {
	files, err := parseGoFiles(root)
	if err != nil {
		return projectInfo{}, err
	}

	constants := collectStringConstants(files)
	models := make(map[string]discoveredModel)
	var order []string
	var parseErrors []error

	// First pass: structs with constellation tags.
	for _, parsed := range files {
		for _, decl := range parsed.file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := typeSpec.Type.(*ast.StructType)
				if !ok || !hasModelTag(st) {
					continue
				}
				model, err := schema.ParseASTStruct(typeSpec.Name.Name, "", st)
				if err != nil {
					parseErrors = append(parseErrors, fmt.Errorf("%s: %w", parsed.path, err))
					continue
				}
				key := strings.ToLower(typeSpec.Name.Name)
				if _, exists := models[key]; !exists {
					order = append(order, key)
				}
				models[key] = discoveredModel{
					model: model,
					file:  parsed.path,
					pos:   typeSpec.Pos(),
					pkg:   parsed.file.Name.Name,
				}
			}
		}
	}
	if len(parseErrors) > 0 {
		return projectInfo{}, errors.Join(parseErrors...)
	}

	// Second pass: TableName() methods may appear before or after the struct.
	for _, parsed := range files {
		for _, decl := range parsed.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "TableName" || fn.Recv == nil ||
				len(fn.Recv.List) != 1 || fn.Body == nil {
				continue
			}
			table, ok := tableNameReturn(fn.Body)
			if !ok {
				continue
			}
			key := strings.ToLower(receiverTypeName(fn.Recv.List[0].Type))
			if entry, ok := models[key]; ok {
				entry.model.Table = table
				models[key] = entry
			}
		}
	}

	// Third pass: SetDatabase and RegisterModel calls.
	var database string
	var missingEnv string
	var registered []string
	for _, parsed := range files {
		aliases := constellationAliases(parsed.file)
		osAliases := packageAliases(parsed.file, "os")
		ast.Inspect(parsed.file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || !aliases[ident.Name] {
				return true
			}
			switch sel.Sel.Name {
			case "SetDatabase":
				if len(call.Args) != 1 {
					return true
				}
				value, envKey, ok := stringOrEnvLiteral(call.Args[0], constants, osAliases)
				if !ok {
					return true
				}
				if value == "" && envKey != "" {
					missingEnv = envKey
					return true
				}
				missingEnv = ""
				if database != "" && database != value {
					return true
				}
				database = value
			case "RegisterModel":
				for _, arg := range call.Args {
					if name := typeNameFromExpr(arg); name != "" {
						registered = append(registered, name)
					}
				}
			}
			return true
		})
	}

	var selected []schema.Model
	if len(registered) > 0 {
		for _, name := range registered {
			key := strings.ToLower(typeBaseName(name))
			entry, ok := models[key]
			if !ok {
				return projectInfo{}, fmt.Errorf("RegisterModel(%s): no model struct with constellation tags found", name)
			}
			selected = append(selected, entry.model)
		}
	} else {
		var found []discoveredModel
		for _, key := range order {
			found = append(found, models[key])
		}
		sort.Slice(found, func(i, j int) bool {
			if found[i].file != found[j].file {
				return found[i].file < found[j].file
			}
			return found[i].pos < found[j].pos
		})
		for _, entry := range found {
			selected = append(selected, entry.model)
		}
	}

	if database == "" && missingEnv != "" {
		return projectInfo{}, fmt.Errorf("environment variable %q used by constellation.SetDatabase is not set", missingEnv)
	}

	sqlFiles, err := findSQLFiles(root, sqlDir)
	if err != nil {
		return projectInfo{}, err
	}

	return projectInfo{
		Database: database,
		Models:   selected,
		SQLFiles: sqlFiles,
	}, nil
}

func parseGoFiles(root string) ([]parsedFile, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path == root {
				return nil
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "vendor" || name == "node_modules" || name == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)

	files := make([]parsedFile, 0, len(paths))
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		files = append(files, parsedFile{path: path, file: file})
	}
	return files, nil
}

func packageAliases(file *ast.File, importPath string) map[string]bool {
	aliases := map[string]bool{}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != importPath {
			continue
		}
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		aliases[name] = true
	}
	return aliases
}

func constellationAliases(file *ast.File) map[string]bool {
	return packageAliases(file, constellationImportPath)
}

func collectStringConstants(files []parsedFile) map[string]string {
	constants := map[string]string{}
	for _, parsed := range files {
		for _, decl := range parsed.file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range valueSpec.Names {
					if i >= len(valueSpec.Values) {
						continue
					}
					if value, ok := stringLiteral(valueSpec.Values[i], nil); ok {
						constants[name.Name] = value
					}
				}
			}
		}
	}
	return constants
}

func stringLiteral(expr ast.Expr, constants map[string]string) (string, bool) {
	value, _, ok := stringOrEnvLiteral(expr, constants, nil)
	return value, ok
}

// stringOrEnvLiteral resolves string literals, string constants, and
// os.Getenv("NAME") calls from source without executing the app. The second
// return value is the environment variable name when os.Getenv was used.
func stringOrEnvLiteral(expr ast.Expr, constants map[string]string, osAliases map[string]bool) (string, string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", "", false
		}
		value, err := strconv.Unquote(e.Value)
		return value, "", err == nil
	case *ast.Ident:
		if constants != nil {
			value, ok := constants[e.Name]
			return value, "", ok
		}
	case *ast.SelectorExpr:
		if constants != nil {
			value, ok := constants[e.Sel.Name]
			return value, "", ok
		}
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Getenv" || len(e.Args) != 1 {
			return "", "", false
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || !osAliases[ident.Name] {
			return "", "", false
		}
		key, ok := stringLiteral(e.Args[0], constants)
		if !ok {
			return "", "", false
		}
		return os.Getenv(key), key, true
	}
	return "", "", false
}

func hasModelTag(st *ast.StructType) bool {
	for _, field := range st.Fields.List {
		if _, ok := schema.TagValue(field.Tag); ok {
			return true
		}
	}
	return false
}

func receiverTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(e.X)
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}

func tableNameReturn(body *ast.BlockStmt) (string, bool) {
	if len(body.List) != 1 {
		return "", false
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", false
	}
	return stringLiteral(ret.Results[0], nil)
}

func typeNameFromExpr(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.UnaryExpr: // &User{}
		return typeNameFromExpr(e.X)
	case *ast.CompositeLit:
		return typeNameFromExpr(e.Type)
	case *ast.CallExpr: // reflect.TypeOf(User{})
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "TypeOf" && len(e.Args) == 1 {
			return typeNameFromExpr(e.Args[0])
		}
	case *ast.SelectorExpr: // models.User{}
		return e.Sel.Name
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return typeNameFromExpr(e.X)
	}
	return ""
}

func typeBaseName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

func findSQLFiles(root, sqlDir string) ([]string, error) {
	dir := sqlDir
	if dir == "" {
		candidate := filepath.Join(root, "migrations")
		info, err := os.Stat(candidate)
		if err != nil || !info.IsDir() {
			return nil, nil
		}
		dir = candidate
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations directory %s: %w", dir, err)
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
