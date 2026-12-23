# PostgreSQL Adapter

A PostgreSQL connection with pooling, built on [pgx](https://github.com/jackc/pgx) and `jmoiron/sqlx`. It has the same shape as the [MySQL adapter](../../mysql/adapter/README.md).

## Usage

```go
import "github.com/endor42/common-go/db/postgres/adapter"

db, err := adapter.Default() // reads the environment variables below
if err != nil {
    log.Fatal(err)
}
defer db.Close()

var name string
err = db.GetDB().GetContext(ctx, &name, "SELECT name FROM users WHERE id = $1", id)
```

Or pass the settings yourself. Anything left out uses its default; `Database` is required.

```go
db, err := adapter.NewPostgresAdapter(adapter.Config{
    Host:     "localhost",
    Database: "myapp",
    Username: "myuser",
    Password: "mypassword",
    SSLMode:  "verify-full",
})
```

`Ping(ctx)` checks the connection and `Stats()` returns pool statistics.

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | Host, or the directory of a Unix socket |
| `DB_PORT` | `5432` | Port |
| `DB_DATABASE` | *(required)* | Database name |
| `DB_USERNAME` | `postgres` | Username |
| `DB_PASSWORD` | *(empty)* | Password; special characters need no escaping |
| `DB_SSLMODE` | `prefer` | `disable`, `allow`, `prefer`, `require`, `verify-ca` or `verify-full` |
| `DB_QUERY_EXEC_MODE` | `cache_statement` | `cache_statement`, `cache_describe`, `describe_exec`, `exec` or `simple_protocol` |
| `DB_CONNECT_TIMEOUT` | `5s` | How long to wait for a connection |
| `DB_MAX_OPEN_CONNS` | `10` | Maximum open connections |
| `DB_MAX_IDLE_CONNS` | `5` | Maximum idle connections |
| `DB_CONN_MAX_LIFETIME` | `5m` | Maximum connection lifetime |
| `DB_CONN_MAX_IDLE_TIME` | `2m` | Maximum connection idle time |

For the limits and durations, `0` means "use the default".

## Differences from the MySQL adapter

- **Invalid settings are errors.** The MySQL adapter ignores a value it cannot parse and uses the default.
- **The pool is smaller.** PostgreSQL allows 100 connections in total by default, shared by every instance of every service. Keep `instances x DB_MAX_OPEN_CONNS` below that.
- **Times are UTC.** The session time zone is UTC, and `TIMESTAMPTZ` values scan as UTC.
- **Placeholders are `$1`, `$2`.** Use `db.Rebind` to convert a query written with `?`.

## Production

- Use `DB_SSLMODE=verify-full`. The default, `prefer`, falls back to an unencrypted connection and does not check the server's certificate. Set `PGSSLROOTCERT` if the certificate is signed by a private authority.
- Behind PgBouncer in transaction mode, prepared statements need PgBouncer 1.21 or later with `max_prepared_statements` set. Otherwise use `DB_QUERY_EXEC_MODE=exec`.

## Testing

```bash
go test ./db/postgres/adapter/

# Against a real server
docker compose -f db/sql/docker-compose.yml up -d --wait postgres
go test -tags=integration -count=1 ./db/postgres/adapter/
```

Set `POSTGRES_TEST_HOST` and `POSTGRES_TEST_PORT` to use a different server.
