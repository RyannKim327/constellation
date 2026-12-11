package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"github.com/RyannKim327/constellation"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

type initOptions struct {
	pwa    bool
	force  bool
	noDeps bool
}

type templateData struct {
	Title      string
	ShortName  string
	PageHTML   string
	CacheName  string
	ThemeColor string
}

type projectFile struct {
	name string
	tmpl string
}

var templateFuncs = template.FuncMap{
	"json": func(value any) (string, error) {
		data, err := json.Marshal(value)
		return string(data), err
	},
	"quote": strconv.Quote,
}

func runInit(args []string) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprintln(out, "Usage: constellation init [--pwa] [--force] [--no-deps] [dir]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Creates a starter Constellation app in dir (default: current directory).")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Flags:")
		flags.PrintDefaults()
	}

	options := initOptions{}
	flags.BoolVar(&options.pwa, "pwa", false, "add a web app manifest, icons, and a service worker")
	flags.BoolVar(&options.force, "force", false, "overwrite existing files")
	flags.BoolVar(&options.noDeps, "no-deps", false, "skip fetching and tidying Go dependencies")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if flags.NArg() > 1 {
		return fmt.Errorf("init accepts at most one directory")
	}

	dir := "."
	if flags.NArg() == 1 {
		dir = flags.Arg(0)
	}

	return initProject(dir, options)
}

func initProject(dir string, options initOptions) error {
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}

	title := titleFromDir(root)
	data := templateData{
		Title:      title,
		ShortName:  shortName(title),
		PageHTML:   starterPage(title),
		CacheName:  strings.TrimPrefix(constellation.Version, "v"),
		ThemeColor: "#0f172a",
	}

	files := []projectFile{
		{name: "main.go", tmpl: "main.go.tmpl"},
		{name: "static/styles.css", tmpl: "styles.css.tmpl"},
		{name: "static/logo.svg", tmpl: "logo.svg.tmpl"},
		{name: ".gitignore", tmpl: "gitignore.tmpl"},
	}
	if options.pwa {
		files = append(files,
			projectFile{name: "pwa.go", tmpl: "pwa.go.tmpl"},
			projectFile{name: "static/manifest.webmanifest", tmpl: "manifest.webmanifest.tmpl"},
			projectFile{name: "static/sw.js", tmpl: "sw.js.tmpl"},
		)
	}

	created := 0
	for _, file := range files {
		body, err := renderTemplate(file.tmpl, data)
		if err != nil {
			return err
		}
		wrote, err := writeFile(root, file.name, body, options.force)
		if err != nil {
			return err
		}
		if wrote {
			created++
		}
	}

	if options.pwa {
		for _, size := range []int{192, 512} {
			name := fmt.Sprintf("static/icon-%d.png", size)
			body, err := iconPNG(size)
			if err != nil {
				return err
			}
			wrote, err := writeFile(root, name, body, options.force)
			if err != nil {
				return err
			}
			if wrote {
				created++
			}
		}
	}

	wroteMod, err := ensureGoMod(root)
	if err != nil {
		return err
	}
	if wroteMod {
		created++
	}

	if created == 0 {
		fmt.Println("No files were written. Use --force to overwrite existing files.")
		return nil
	}

	if !options.noDeps {
		syncDependencies(root)
	}

	fmt.Printf("\nConstellation project initialized in %s\n\n", root)
	if options.noDeps {
		fmt.Println("Dependencies were not fetched; run `go mod tidy` before building.")
		fmt.Println()
	}
	fmt.Println("Next steps:")
	fmt.Println("  go run .")
	fmt.Println("  constellation dev")
	if options.pwa {
		fmt.Println("\nPWA enabled: /manifest.webmanifest, /sw.js, and app icons are served by the app.")
	}

	return nil
}

func renderTemplate(name string, data templateData) ([]byte, error) {
	raw, err := templateFS.ReadFile("templates/" + name)
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New(name).Funcs(templateFuncs).Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse template %s: %w", name, err)
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return nil, fmt.Errorf("render template %s: %w", name, err)
	}

	body := buffer.Bytes()
	if strings.HasSuffix(name, ".go.tmpl") {
		body, err = format.Source(body)
		if err != nil {
			return nil, fmt.Errorf("format generated %s: %w", name, err)
		}
	}

	return body, nil
}

func writeFile(root, name string, body []byte, force bool) (bool, error) {
	target := filepath.Join(root, name)

	exists := false
	if _, err := os.Stat(target); err == nil {
		exists = true
	} else if !os.IsNotExist(err) {
		return false, err
	}

	if exists && !force {
		fmt.Printf("skip %s (already exists)\n", name)
		return false, nil
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(target, body, 0o644); err != nil {
		return false, err
	}

	if exists {
		fmt.Printf("overwrite %s\n", name)
	} else {
		fmt.Printf("create %s\n", name)
	}
	return true, nil
}

func ensureGoMod(root string) (bool, error) {
	path := filepath.Join(root, "go.mod")
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}

	body := fmt.Sprintf(
		"module %s\n\ngo 1.27.0\n\nrequire github.com/RyannKim327/constellation %s\n",
		moduleName(root),
		constellation.Version,
	)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return false, err
	}

	fmt.Println("create go.mod")
	return true, nil
}

func syncDependencies(root string) {
	if _, err := exec.LookPath("go"); err != nil {
		fmt.Fprintln(os.Stderr, "warning: go was not found; install Go and run `go mod tidy`.")
		return
	}

	fmt.Printf("Fetching github.com/RyannKim327/constellation@%s...\n", constellation.Version)
	if err := runGo(root, "get", "github.com/RyannKim327/constellation@"+constellation.Version); err != nil {
		fmt.Fprintf(os.Stderr, "warning: go get failed: %v\n", err)
		fmt.Fprintln(os.Stderr, "run `go get github.com/RyannKim327/constellation@latest` and `go mod tidy`.")
		return
	}

	if err := runGo(root, "mod", "tidy"); err != nil {
		fmt.Fprintf(os.Stderr, "warning: go mod tidy failed: %v\n", err)
		fmt.Fprintln(os.Stderr, "run `go mod tidy` to finish setting up dependencies.")
	}
}

func runGo(root string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

var moduleSanitizer = regexp.MustCompile(`[^a-zA-Z0-9._~-]+`)

func moduleName(root string) string {
	name := strings.ToLower(filepath.Base(root))
	name = moduleSanitizer.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")
	if name == "" || name == "." {
		name = "constellation-app"
	}
	return name
}

func titleFromDir(root string) string {
	name := filepath.Base(root)
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.ReplaceAll(name, "_", " ")
	words := strings.Fields(name)
	for i, word := range words {
		runes := []rune(strings.ToLower(word))
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		words[i] = string(runes)
	}
	if len(words) == 0 {
		return "Constellation App"
	}
	return strings.Join(words, " ")
}

func shortName(title string) string {
	runes := []rune(title)
	if len(runes) <= 12 {
		return title
	}

	words := strings.Fields(title)
	if len(words) > 0 {
		first := []rune(words[0])
		if len(first) <= 16 {
			return words[0]
		}
	}

	return string(runes[:12])
}

func starterPage(title string) string {
	return fmt.Sprintf(
		`<div class="page-shell"><h1 class="text-3xl font-bold">%s</h1><p class="mt-2 text-slate-400">Built with Constellation.</p></div>`,
		html.EscapeString(title),
	)
}

func iconPNG(size int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	background := color.RGBA{R: 15, G: 23, B: 42, A: 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{C: background}, image.Point{}, draw.Src)

	accent := color.RGBA{R: 251, G: 146, B: 60, A: 255}
	dim := color.RGBA{R: 148, G: 163, B: 184, A: 255}
	bright := color.RGBA{R: 226, G: 232, B: 240, A: 255}

	points := []image.Point{
		{X: size * 22 / 100, Y: size * 30 / 100},
		{X: size * 42 / 100, Y: size * 62 / 100},
		{X: size * 68 / 100, Y: size * 38 / 100},
		{X: size * 80 / 100, Y: size * 72 / 100},
	}

	lineWidth := max(1, size/96)
	for i := 0; i < len(points)-1; i++ {
		drawLine(img, points[i], points[i+1], dim, lineWidth)
	}

	radius := max(2, size/28)
	for i, point := range points {
		star := accent
		if i == 1 || i == 3 {
			star = bright
		}
		fillCircle(img, point, radius, star)
	}

	fillCircle(img, image.Pt(size*78/100, size*20/100), max(1, size/60), color.RGBA{R: 251, G: 191, B: 36, A: 255})

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func drawLine(img *image.RGBA, from, to image.Point, shade color.Color, width int) {
	dx := abs(to.X - from.X)
	dy := abs(to.Y - from.Y)
	stepX := -1
	if from.X < to.X {
		stepX = 1
	}
	stepY := -1
	if from.Y < to.Y {
		stepY = 1
	}

	err := dx - dy
	for {
		fillCircle(img, from, max(1, width/2), shade)
		if from == to {
			return
		}

		double := 2 * err
		if double > -dy {
			err -= dy
			from.X += stepX
		}
		if double < dx {
			err += dx
			from.Y += stepY
		}
	}
}

func fillCircle(img *image.RGBA, center image.Point, radius int, shade color.Color) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				img.Set(center.X+x, center.Y+y, shade)
			}
		}
	}
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
