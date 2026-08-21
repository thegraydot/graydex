# graydex

![Build Status](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/tag.yml?style=flat&logo=github) ![Test Status](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/tag.yml?style=flat&label=test&logo=github)

![Release Version](https://img.shields.io/github/v/release/thegraydot/graydex?style=flat&logo=github) ![Release downloads](https://img.shields.io/github/downloads/thegraydot/graydex/total?label=downloads&logo=github)

![Go Version](https://img.shields.io/github/go-mod/go-version/thegraydot/graydex?logo=go) ![Code Coverage](https://img.shields.io/badge/Coverage-83.7%25-blue?logo=go)

Track any personal collection from a schema you define.

## What

- A **collection** is a directory under `~/.graydex` holding a TOML schema and a SQLite database
- A **schema** is your field definitions; graydex manages only the `id` column, every other column is yours
- Import from CSV or JSON, export to CSV, JSON, or a self-contained static web site
- No server, no account, and no fixed idea of what a "collection" is

## Installation

Download a pre-built binary from the [releases page](https://github.com/thegraydot/graydex/releases), or install from source:

```sh
go install github.com/thegraydot/graydex@latest
```

## Quick start

Create the collection:

```sh
graydex schema init records
```

Replace `~/.graydex/records/schema.toml` with:

```toml
[collection]
name         = "records"
display_name = "Records"

id_fields = ["artist", "title"]

[[fields]]
name     = "artist"
type     = "string"
required = true
web      = true

[[fields]]
name     = "title"
type     = "string"
required = true
web      = true

[[fields]]
name   = "format"
type   = "enum"
values = ["LP", "EP", "Single"]
web    = true

[[fields]]
name    = "quantity"
type    = "int"
default = 1
web     = true
```

Save this as `records.csv`:

```text
artist,title,format,quantity
Fleetwood Mac,Rumours,LP,1
Portishead,Dummy,LP,2
Aphex Twin,Windowlicker,Single,1
```

Import it, then build the site:

```sh
$ graydex import records records.csv
Imported 3 item(s) into Records

$ graydex export web
Exported 1 collection(s) to graydex-export/index.html
```

Open `graydex-export/index.html` in a browser. Run the same import again and nothing is duplicated:

```sh
$ graydex import records records.csv
Imported 0 item(s) into Records, skipped 3 duplicate(s)
```

That is the `id_fields` line doing its work. See [deterministic ids](#deterministic-ids).

## How it works

Each collection is a directory under `~/.graydex`:

```text
~/.graydex/
  records/
    schema.toml   <- your field definitions
    records.db    <- SQLite database
```

The database is a plain SQLite file holding one table, named after the collection. Open it in DBeaver, the `sqlite3` CLI, or anything else to browse, edit, or query it directly:

```sh
sqlite3 ~/.graydex/records/records.db "SELECT artist, title FROM records ORDER BY artist;"
```

## Schema

A schema has one `[collection]` table and any number of `[[fields]]` entries.

### Collection options

| Option | Description |
|---|---|
| `name` | Collection id, matches the directory name |
| `display_name` | Human-readable name, shown in the web export |
| `id_fields` | Fields whose values derive each row's id |
| `id_strategy` | `hash` (default) or `composite` |

Unknown keys are rejected, so a misspelled `id_feilds` fails validation instead of silently disabling deterministic ids.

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

Import rejects any value that does not match its declared type. Where real data is irregular, type the field as `string` rather than losing rows: issue numbers like `4 (204)`, or purchase dates recorded as `YYYY-MM`, will never parse as `int` or `date`.

### Field options

| Option | Description |
|---|---|
| `required` | Import rejects the row if this field is blank |
| `web` | Include this field in the web export |
| `default` | Value used when the field is blank |
| `values` | Required for `enum`, defines the allowed list |

`web = false` is how you keep things out of the page you share. Prices, suppliers and order numbers usually belong in the database but not in the export.

### Deterministic ids

Without `id_fields`, every import creates new rows with random UUIDs, so importing the same file twice duplicates everything. Set `id_fields` to the columns that uniquely identify an item and each row's id is derived from those values instead, so re-running an import skips rows that already exist.

```toml
id_fields = ["artist", "title"]
```

`id_strategy` controls how those values become a UUIDv5:

| Strategy | Hash input | Use when |
|---|---|---|
| `hash` (default) | The values, joined with a control character | Anything |
| `composite` | The values, joined with `_` | You want the key reproducible outside graydex |

`composite` exists so that input is a readable key you can document and regenerate elsewhere:

```toml
id_strategy = "composite"
id_fields   = ["set_name", "card_number", "treatment"]
```

```text
AZEROTH_001_orig   ->   8d0974cf-f385-52b6-bd9e-7298d4e3c16a
{SET}_{NUMBER}_{TREATMENT}
```

**Only use `composite` when your id values cannot contain underscores.** Because the parts are joined with `_`, the values `["x_y", "z"]` and `["x", "y_z"]` both produce the key `x_y_z` and therefore the same id, so the second row is skipped as a duplicate. Set codes, zero-padded numbers and fixed treatment codes are safe; free text is not. The default `hash` strategy has no such restriction.

The `--id` flag overrides `id_fields` for a single run:

```sh
graydex import records records.csv --id artist,title
```

### Extending a schema

Add a new field to `schema.toml` and run any command. The new column is migrated in automatically. Renaming a field or changing its type is a breaking change and must be handled manually in SQLite.

## Importing

```sh
graydex import records records.csv
graydex import records records.json
```

The format is inferred from the file extension. A `.json` file must contain an array of objects, anything else is parsed as CSV. For CSV, graydex detects whether the first row is a header by matching column names against your schema, overridden with `--header` or `--no-header`. Unknown columns and keys are ignored, as is any incoming `id` value.

**Import only ever adds.** It never updates an existing row. If you change data that is already imported, the row with that id is skipped, not overwritten. To apply edits in bulk, delete the database and re-import:

```sh
rm ~/.graydex/records/records.db
graydex import records records.csv
```

**Import is all-or-nothing.** Every row is validated before anything is written. If any row fails, nothing is imported and every error is listed with its row number:

```text
Import aborted: 2 row(s) failed validation, nothing was written

  row 551: field "cost": validation error: field "cost" expects a number, got "1,100.00"
  row 562: field "is_slabbed": validation error: field "is_slabbed" expects true/false, got "$34.99"

Fix the input data and run the import again.
```

## Exporting

```sh
graydex export csv records     # -> records.csv
graydex export json records    # -> records.json
graydex export web             # -> graydex-export/index.html
```

| Flag | Applies to | Description |
|---|---|---|
| `--output` | all | Destination file, or directory for `web` |
| `--collections` | `web` | Limit which collections the site includes |
| `--summarise` | `web` | Group identical rows, drop the id column, sum `quantity` |

The web export is a single self-contained `index.html` holding every collection, with all styling and data inlined. It has a table view and a card view, sortable columns, per-column filters (dropdowns for enum fields), a global search box, and pagination. It has no external dependencies, works offline, is responsive down to phone width, and includes a print stylesheet. Only fields marked `web = true` are included.

`--summarise` matters when your schema models one row per purchase. If the same booster box was bought twice in different orders, the two rows differ only in price, date and order number, all of which are `web = false`, so the plain export shows two identical-looking rows. With `--summarise` they become one row with `quantity` 2.

The output directory can be served by any static host with no configuration, and a `.nojekyll` file is written alongside `index.html` so GitHub Pages serves the directory verbatim rather than running Jekyll over it. You can also just open `index.html` from disk.

## Example schemas

The [`examples/`](examples/) directory holds working schemas, each demonstrating a different way to model a collection. Copy one to `~/.graydex/<name>/schema.toml` and edit it.

| Schema | Model | Shows |
|---|---|---|
| [`comics.toml`](examples/comics.toml) | One row per comic | Typing irregular real-world data as `string` to keep it importable |
| [`wow-tcg-singles.toml`](examples/wow-tcg-singles.toml) | One row per card, as a checklist | `id_strategy = "composite"`, and `quantity` defaulting to 0 so an imported set starts as a want-list |
| [`wow-tcg-sealed.toml`](examples/wow-tcg-sealed.toml) | One row per purchase | Putting `order_id` in `id_fields` so repeat purchases stay distinct, and `web = false` on prices |

The two WoW TCG schemas are deliberate opposites, and choosing between them is the main decision you make when writing a schema. A checklist answers "which do I still need"; a purchase log answers "what did this cost me". Neither answers the other well.

## Commands

```sh
graydex schema init <name>              # create a new collection schema
graydex schema list                     # list all collections
graydex schema validate <name>          # check a schema is valid
graydex import <collection> <file>      # import from CSV or JSON
graydex export csv|json <collection>    # export a collection
graydex export web                      # build the static site
graydex version                         # print the version
```

Every command takes `--help` for its full flag list, and `--verbose` for detail on what it is doing.

## Development

```sh
make help      # list all targets
make ci        # fmt_check, mod_check, vet, test
make build     # build to dist/graydex
make check     # validate the embedded web templates
```
