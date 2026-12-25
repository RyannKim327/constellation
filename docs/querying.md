# Querying the database

The `db` package adds an ORM-style API on top of `database/sql` and the same Go
structs used by [Database migrations](migrations.md). It reads the connection set
by `constellation.SetDatabase`, so you do not repeat your DSN.

Go methods cannot declare type parameters, so the query builders are package
functions that take the connection as their first argument: `db.Select[User](conn)`,
`db.Update[User](conn)`, and `db.Delete[User](conn)`.

## Opening a connection

```go
import (
    "log"

    "github.com/RyannKim327/constellation"
    "github.com/RyannKim327/constellation/db"
)

type User struct {
    ID    int64  `constellation:"pk,auto"`
    Name  string `constellation:"varchar(120),not null"`
    Email string `constellation:"varchar(255),unique,not null"`
}

func main() {
    constellation.SetDatabase("database.sqlite")

    conn, err := db.Open()
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // ... register endpoints and pass conn to handlers ...
    constellation.StartServer(css, logo)
}
```

`db.Open` detects the driver from `SetDatabase` (SQLite, PostgreSQL, or MySQL)
and pings the database. Use `db.OpenDSN(dsn)` to connect to a different database
without changing the framework setting. `*db.DB` embeds `*sql.DB`, so `Exec`,
`Query`, `QueryRow`, `Begin`, and `Close` are available directly.

## Insert

```go
user := User{Name: "Alice", Email: "alice@example.com"}
if err := db.Insert(conn, &user); err != nil {
    log.Fatal(err)
}
// user.ID now holds the generated primary key.
```

`Insert` omits the auto-incrementing key when it is zero and fills it back in
after the insert (`LastInsertId` on SQLite/MySQL, `RETURNING` on PostgreSQL).
Fields with `default:` or nullable fields that hold their Go zero value are also
omitted so database defaults and `NULL` apply. Pass a non-zero primary key to
insert a row with an explicit ID.

## Select

```go
// One row (sql.ErrNoRows if nothing matches).
user, err := db.Select[User](conn).Where("id = ?", 1).First()

// Multiple rows with filtering, ordering, and pagination.
users, err := db.Select[User](conn).
    Columns("id", "name", "email").
    Where("name LIKE ?", "A%").
    Where("email IS NOT NULL").
    OrderBy("id DESC").
    Limit(10).
    Offset(20).
    All()
```

- `Where` appends conditions with `AND`; always use `?` placeholders for values.
- `Columns` and `OrderBy` accept model column names (or `column ASC|DESC`) and
  validate them against the model; unknown names return an error.
- `All` returns `[]T`, and `First` adds `LIMIT 1` and returns `sql.ErrNoRows` if
  no row exists.
- Rows are mapped by column name to struct fields. `bool`, `time.Time`,
  `*T` pointer fields, and `sql.Null*` types are handled; extra columns in the
  result (for example from a raw join) are ignored.

To run arbitrary SQL, use the embedded methods:

```go
rows, err := conn.Query("SELECT id, name FROM user WHERE email = ?", email)
```

When interpolating identifiers into raw SQL, use `conn.QuoteIdent(name)`.

## Update

```go
result, err := db.Update[User](conn).
    Set("name", "Alicia").
    Where("id = ?", user.ID).
    Exec()

// Or assign several columns from a map or a struct.
_, err = db.Update[User](conn).
    SetMap(map[string]any{"name": "Alicia", "email": "alicia@example.com"}).
    Where("id = ?", user.ID).
    Exec()

_, err = db.Update[User](conn).
    SetStruct(User{Name: "Alicia"}).
    Where("id = ?", user.ID).
    Exec()
```

`SetStruct` skips zero values and primary keys. `Set` and `SetMap` validate
column names against the model. An `UPDATE` without `Where` returns an error
unless `AllRows()` is called explicitly.

## Delete

```go
result, err := db.Delete[User](conn).Where("id = ?", user.ID).Exec()
```

Like `Update`, a `DELETE` without `Where` is rejected unless `AllRows()` is
called.

## SQL generation and dialect handling

Each builder has a `SQL() (string, []any, error)` method that returns the
statement and arguments without executing it — useful for logging or debugging.
All builders use `?` placeholders in expressions and convert them to `$1`, `$2`,
... for PostgreSQL, including numbering across `SET` and `WHERE` clauses. Table
and column names are quoted for the active dialect.

The `db` package imports pure-Go drivers for SQLite (`modernc.org/sqlite`),
PostgreSQL (`github.com/jackc/pgx/v5/stdlib`), and MySQL
(`github.com/go-sql-driver/mysql`). The root `constellation` package itself
remains free of third-party dependencies.
