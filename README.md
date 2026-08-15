# graydex

![Build Status](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/tag.yml?style=flat&logo=github) ![Test Status](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/tag.yml?style=flat&label=test&logo=github)

![Release Version](https://img.shields.io/github/v/release/thegraydot/graydex?style=flat&logo=github) ![Release downloads](https://img.shields.io/github/downloads/thegraydot/graydex/total?label=downloads&logo=github)

![Go Version](https://img.shields.io/github/go-mod/go-version/thegraydot/graydex?logo=go) ![Code Coverage](https://img.shields.io/badge/Coverage-83.6%25-blue?logo=go)

A CLI tool for tracking any personal collection. You define the schema, graydex handles storage, import, export, and a self-contained web view.

## Install

```text
go install github.com/thegraydot/graydex@latest
```

## Quick start

```text
# Create a collection
graydex schema init comics

# Define your fields
$EDITOR ~/.graydex/comics/schema.toml

# Import your data
graydex import comics comics.csv

# Generate a web page
graydex export web
```

## How it works

Each collection lives in its own directory under `~/.graydex`:

```text
~/.graydex/
  comics/
    schema.toml   <- your field definitions
    comics.db     <- SQLite database
```

The database is a plain SQLite file. Open it in DBeaver, the `sqlite3` CLI, or anything else to browse, edit, or query it directly. graydex does not try to replace those tools.

The only column graydex manages is `id`, a UUID. Every other column comes from your schema.

## Commands

```text
graydex schema init <name>        Create a new collection schema
graydex schema list               List all collections
graydex schema validate <name>    Check a schema is valid

graydex import <collection> <file>    Import from CSV or JSON

graydex export csv <collection>       Export to CSV
graydex export json <collection>      Export to JSON
graydex export web                    Generate a static web page

graydex version                   Print the version
graydex --verbose <command>       Verbose output on any command
```

## Schema

```toml
[collection]
name         = "tcg-singles"
display_name = "TCG Singles"

# Derive each item's UUID from these fields so re-importing the same
# file skips rows that already exist instead of duplicating them.
id_fields = ["set_name", "card_name", "foil"]

[[fields]]
name     = "card_name"
type     = "string"
required = true
web      = true

[[fields]]
name     = "set_name"
type     = "string"
required = true
web      = true

[[fields]]
name   = "rarity"
type   = "enum"
values = ["Common", "Uncommon", "Rare", "Epic", "Legendary"]
web    = true

[[fields]]
name    = "foil"
type    = "bool"
default = false
web     = true

[[fields]]
name    = "quantity"
type    = "int"
default = 1
web     = true

[[fields]]
name = "purchase_price"
type = "float"
web  = true

[[fields]]
name = "tcg_url"
type = "url"
web  = true

[[fields]]
name = "notes"
type = "string"
web  = false
```

### Field types

| Type | Description |
|---|---|
| `string` | Free text |
| `int` | Integer number |
| `float` | Decimal number |
| `bool` | true/false (accepts true, yes, 1, y and their negatives) |
| `enum` | One value from a defined list, requires `values` |
| `date` | Date in YYYY-MM-DD format |
| `url` | URL, rendered as a clickable link in the web export |

### Field options

| Option | Description |
|---|---|
| `required` | Import rejects the row if this field is blank |
| `web` | Include this field in the web export |
| `default` | Value used when the field is blank |
| `values` | Required for `enum`, defines the allowed list |

### Deterministic ids

Without `id_fields`, every import creates new rows with random UUIDs, so importing the same file twice duplicates everything.

Set `id_fields` to the columns that uniquely identify an item, and each row's UUID is derived from those values instead. Re-running the same import then skips rows that already exist. Duplicates within a single file are skipped too.

```toml
id_fields = ["set_name", "card_name", "foil"]
```

The `--id` flag overrides this for a single run:

```text
graydex import tcg-singles cards.csv --id set_name,card_name
```

### Extending a schema

Add a new field to `schema.toml` and run any command. The new column is migrated in automatically. Renaming a field or changing its type is a breaking change and must be handled manually in SQLite.

## Importing

```text
graydex import comics comics.csv
graydex import comics comics.json
```

The format is inferred from the file extension. A `.json` file must contain an array of objects; anything else is parsed as CSV.

For CSV, graydex detects whether the first row is a header by matching column names against your schema. Override with `--header` or `--no-header`.

**Import is all-or-nothing.** Every row is validated before anything is written. If any row fails, nothing is imported and every error is listed with its row number:

```text
Import aborted: 2 row(s) failed validation, nothing was written

  row 551: field "cost": validation error: field "cost" expects a number, got "1,100.00"
  row 562: field "is_slabbed": validation error: field "is_slabbed" expects true/false, got "$34.99"

Fix the input data and run the import again.
```

Unknown columns and keys are ignored. Any incoming `id` value is ignored; graydex generates its own.

## Exporting

```text
graydex export csv comics
graydex export csv comics --output backup.csv

graydex export json comics

graydex export web
graydex export web --output ./site
graydex export web --collections comics,tcg-singles
```

The web export produces a self-contained `index.html` containing every collection, with all styling and data inlined. It has no external dependencies, so it works offline and needs no build step.

Features: a table view and a card view, sortable columns, per-column filters (dropdowns for enum fields), a global search box, and pagination. It is responsive down to phone width and includes a print stylesheet. Only fields marked `web = true` are included.

### Deploying

The output directory can be served by any static host with no configuration. A `.nojekyll` file is written alongside `index.html` so GitHub Pages serves the directory verbatim rather than running Jekyll over it.

```text
graydex export web --output ./site
```

To publish on GitHub Pages, commit the output directory and point Pages at it, or push it to a `gh-pages` branch. The same directory works unchanged on Netlify, Cloudflare Pages, Vercel, or an S3 bucket. You can also just open `index.html` from disk in a browser.

## Example schemas

The `examples/` directory has ready-to-edit schemas:

- `comics.toml` - comic books, matching a typical export CSV
- `tcg-singles.toml` - single trading cards
- `tcg-sealed.toml` - sealed product

Copy one to `~/.graydex/<name>/schema.toml` and edit it.

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/BurntSushi/toml` | Schema file parsing |
| `github.com/spf13/cobra` | CLI framework |
| `modernc.org/sqlite` | Pure-Go SQLite driver, no CGO |

Everything else is the Go standard library.

## Development

```text
make help           List all targets
make ci             fmt_check, mod_check, vet, test
make build          Build to dist/graydex
make test           Run tests with the race detector
```
