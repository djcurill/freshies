## Migrations

Db migrations are handled using [goose](https://pressly.github.io/goose/).

## Adding a new migration file

```
goose -dir ./db/migrations create <file> sql
```
