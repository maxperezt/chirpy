# Chirpy

A social network like twitter.

A learning project to practice building HTTP Servers with Go :).

## Prequesites

- Go
- [Goose](https://github.com/pressly/goose#install)
- [sqlc](https://sqlc.dev)

## Structure

- assets/: any non html or code files to be served.
- sql/schema/: database migrations.
- sql/queries/: queries to be converted to code by sqlc
- internal/database: sqlc generated code from queries.
- internal/auth: authentication handling.