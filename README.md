gator is a command-line RSS aggregator backed by PostgreSQL.

Requirements
------------

Go 1.27+, PostgreSQL, and [goose](https://github.com/pressly/goose) for migrations.

Install
-------

    go install github.com/shidou26/blog-aggregator@latest

The binary is named `blog-aggregator`; use `go build -o gator .` from a clone to
get `gator`.

Setup
-----

Create the database and apply the schema from a clone of this repo:

    sudo -u postgres psql -c 'CREATE DATABASE gator;'
    cd sql/schema
    goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up

Then create `~/.gatorconfig.json`:

```json
{"db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"}
```

Usage
-----

    gator register shidou
    gator addfeed "Lane's Blog" https://www.wagslane.dev/index.xml
    gator agg 1m        # scrape feeds every minute; leave running
    gator browse 5      # latest 5 posts from feeds you follow

Other commands: `login`, `users`, `feeds`, `follow`, `unfollow`, `following`,
and `reset`, which deletes everything.
