# Database migrations

Constellation can create and update database tables from Go structs, similar to
Django's model migrations. You describe your tables with struct tags, set the
database in `main`, and run `constellation migrate`.

The command reads your Go source with `go/ast`: it does not execute `main`, so
the HTTP server is not started while migrating.

## Setting the database

Call `constellation.SetDatabase` in `main`:

```go
func main() {
    constellation.SetDatabase("database.sqlite")
    // or: constellation.SetDatabase(os.Getenv("DATABASE_URL"))
    // ... register endpoints ...
    constellation.StartServer(css, logo)
}
```

`SetDatabase` accepts a file path for SQLite or a connection URL for PostgreSQL
or MySQL. For hosted databases, `os.Getenv("DATABASE_URL")` is also read from
the environment by the migrate command. The driver is detected from the value:

| Value | Driver | Dialect |
| ----- | ------ | ------- |
| `database.sqlite`, `data/app.db`, `sqlite://data/app.db` | `sqlite` | SQLite |
| `postgres://...`, `postgresql://...` | `pgx` | PostgreSQL |
| `mysql://...`, `user:pass@tcp(host:3306)/db` | `mysql` | MySQL |

Relative SQLite paths are resolved from the directory passed to `--dir` (the
current directory by default). Hosted PostgreSQL databases such as Neon,
Supabase, and Aiven work with their `postgres://` connection URLs, including
`sslmode=require`. Hosted MySQL URLs such as Aiven's `mysql://...?sslmode=require`
are converted to the TLS-enabled DSN expected by the MySQL driver.

## Declaring models

Any struct in your project with at least one `constellation` field tag is a
model. Table names are the snake_case form of the struct name (`User` becomes
`user`, `BlogPost` becomes `blog_post`). Each field's column name is the
snake_case form of the field name; use `column:` to override it.

```go
type User struct {
    ID        int64     `constellation:"pk,auto"`
    Name      string    `constellation:"varchar(120),not null"`
    Email     string    `constellation:"varchar(255),unique,not null"`
    Status    string    `constellation:"default:active"`
    CreatedAt time.Time `constellation:"default:CURRENT_TIMESTAMP"`
    Notes     *string   `constellation:"text,null"`
}
```

If no field is marked `pk`, an implicit auto-incrementing `id` primary key is
added, just like Django. To choose a different table name, add a `TableName`
method:

```go
func (User) TableName() string { return "users" }
```

`constellation.RegisterModel(User{})` is optional for migrations but registers
the model for runtime introspection via `constellation.Models()`. If any
`RegisterModel` calls are present, only the listed models are migrated (in the
order they are registered).

### Tag options

Tags are comma-separated options. The first SQL type option (or `type:...`)
sets the column's SQL type explicitly; otherwise it is inferred from the Go
type.

| Option | Meaning |
| ------ | ------- |
| `pk` | Primary key column |
| `auto` | Auto-incrementing primary key |
| `not null` (or `notnull`) | Reject NULL values |
| `null` | Allow NULL values (also implied by `*T` and `sql.Null*` types) |
| `unique` | Add a UNIQUE constraint |
| `index` | Create an index on the column |
| `column:name` | Override the column name |
| `type:SQL_TYPE` | Explicit SQL type |
| `default:value` | Default value or SQL expression |
| `-` | Ignore the field |

An explicit SQL type may be written directly as the first option, for example
`constellation:"varchar(120),not null"` or `constellation:"decimal(10,2)"`.
Quoted strings, numbers, `NULL`, `TRUE`, `FALSE`, `CURRENT_TIMESTAMP`, and
`NOW()` are emitted as SQL defaults; other bare words are quoted as string
literals.

### Go type mapping

| Go type | SQLite | PostgreSQL | MySQL |
| ------- | ------ | ---------- | ----- |
| `int`, `int64`, `uint*` | `INTEGER` | `BIGINT` | `BIGINT` |
| `float32`, `float64` | `REAL` | `DOUBLE PRECISION` | `DOUBLE` |
| `bool` | `INTEGER` | `BOOLEAN` | `BOOLEAN` |
| `string` | `TEXT` | `TEXT` | `VARCHAR(255)` |
| `time.Time` | `TIMESTAMP` | `TIMESTAMPTZ` | `DATETIME` |
| `[]byte` | `BLOB` | `BYTEA` | `BLOB` |

Auto-incrementing keys use `INTEGER PRIMARY KEY AUTOINCREMENT` on SQLite,
`BIGSERIAL`/`SERIAL PRIMARY KEY` on PostgreSQL, and
`BIGINT AUTO_INCREMENT PRIMARY KEY` on MySQL.

## Running migrations

From your app's root directory:

```bash
constellation migrate
```

Or run it directly from the framework source:

```bash
go run github.com/RyannKim327/constellation/cmd/constellation migrate
```

Flags:

| Flag | Description |
| ---- | ----------- |
| `--dir <path>` | Project root to scan (default `.`) |
| `--sql-dir <path>` | Directory with additional `.sql` files (default: `./migrations` if present) |
| `--dry-run` | Print the generated SQL without connecting to the database |

Applied migration names are recorded in a `migrations` table
(`name`, `executed_at`), so re-running the command skips work that has already
been done. Each migration and its history record run in a single transaction.

### Adding raw SQL migrations

Put `.sql` files in `migrations/` (or pass `--sql-dir`) to run extra statements
such as seed data or custom constraints. Files are executed in sorted filename
order after the model migrations, and each statement is tracked by its filename.
Statements may be separated by semicolons; comments and semicolons inside
string literals are handled correctly.

## Evolving models

When a field is added to an existing model and `constellation migrate` runs
again, Constellation adds the missing column with `ALTER TABLE ... ADD COLUMN`
and records it as `alter_<table>_<column>`. Nothing is dropped or altered
destructively: removed fields and columns that exist only in the database are
reported as warnings, and changing a column's type does not rewrite the column.
Use a raw `.sql` migration for destructive or type-changing alterations.

SQLite cannot add a `PRIMARY KEY`, `UNIQUE`, or `NOT NULL` column without a
constant default to an existing table, so those constraints are omitted from
generated `ALTER TABLE` statements.

## Querying migrated tables

Once the tables exist, use the [`db` package](querying.md) to insert and query
rows using the same model structs:

```go
import "github.com/RyannKim327/constellation/db"

conn, err := db.Open()
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

user := User{Name: "Alice", Email: "alice@example.com"}
err = db.Insert(conn, &user)
users, err := db.Select[User](conn).Where("name = ?", "Alice").All()
```

## Limitations

- Only one auto-incrementing primary key per model; composite primary keys are
  supported when none of the key columns are auto-incrementing.
- Model discovery reads Go source files, so dynamically constructed struct tags
  are not supported.
- `RegisterModel` calls with computed values (not struct literals or type
  expressions) are ignored by source discovery.
