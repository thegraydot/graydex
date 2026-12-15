# graydex

![Release Build](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/tag.yml?style=flat&label=release&logo=github) ![Main Build](https://img.shields.io/github/actions/workflow/status/thegraydot/graydex/main.yml?style=flat&label=main&logo=github)

![Release Version](https://img.shields.io/github/v/release/thegraydot/graydex?style=flat&logo=github) ![Release downloads](https://img.shields.io/github/downloads/thegraydot/graydex/total?style=flat&label=downloads&logo=github)

![Go Version](https://img.shields.io/github/go-mod/go-version/thegraydot/graydex?style=flat&logo=go) ![Code Coverage](https://img.shields.io/badge/Coverage-83.7%25-blue?style=flat&logo=go)

Track any personal collection in SQLite with fields you define in a TOML schema, import it from CSV or JSON, and share it as a single self-contained web page

## Overview

A spreadsheet holds any collection, but it checks nothing you type and is awkward to share. An app made for records, comics or cards decides for you what an item has. graydex keeps each collection in a SQLite database, with the fields you write in a schema. An import that breaks the schema writes nothing, and importing the same file twice adds nothing twice. The web export is one HTML file that works offline.

graydex is released for Linux, macOS and Windows, and is tested on Linux. It has no server and no accounts. It adds items and exports them, and leaves editing a stored item to any SQLite tool.

## Installation

graydex is a single binary. Download one from the [releases page](https://github.com/thegraydot/graydex/releases), or use the installer script:

```sh
curl -fsSL https://github.com/thegraydot/graydex/releases/latest/download/install.sh | bash
```

On Windows, use the PowerShell installer script:

```powershell
irm https://github.com/thegraydot/graydex/releases/latest/download/install.ps1 | iex
```

You can also install with Go:

```sh
go install github.com/thegraydot/graydex@latest
```

To build from a clone, which needs the Go version named in `go.mod`, run `make build`. It writes the binary to `dist/graydex`.

The installer scripts leave shell completion alone. `graydex completion <shell> --help` shows how to load it.

## Usage

### Start a collection

Use this for each kind of item you collect. `schema init` writes a commented template that lists every field type and option:

```console
$ graydex schema init records
Created schema at /home/jdoe/.graydex/records/schema.toml
Edit the schema, then run: graydex import records <file>
```

Replace the template with your fields. This schema is for records:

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

```console
$ graydex schema validate records
Schema "Records" is valid (4 fields defined)
```

### Import a file

Use this to add items in bulk, such as a spreadsheet saved as `records.csv`:

```text
artist,title,format,quantity
Fleetwood Mac,Rumours,LP,1
Portishead,Dummy,LP,2
Aphex Twin,Windowlicker,Single,1
```

```console
$ graydex import records records.csv
Imported 3 item(s) into Records
$ graydex import records records.csv
Imported 0 item(s) into Records, skipped 3 duplicate(s)
```

The second run adds nothing, because `id_fields` makes each item's id from its artist and title.

### When an import fails

graydex checks every row before it writes any, so one bad row stops the whole file:

```console
$ graydex import records more.csv
Import aborted: 2 row(s) failed validation, nothing was written

  row 2: field "format": validation error: field "format" must be one of [LP, EP, Single], got "CD"
  row 3: field "quantity": validation error: field "quantity" expects an integer, got "two"

Fix the input data and run the import again.
import failed validation
```

Row numbers count the header as row 1.

### Share it as a web page

Use this to show a collection to someone else. `export web` writes every collection to one HTML file, with a table view and a card view, sorting, filters and search:

```console
$ graydex export web
Exported 1 collection(s) to graydex-export/index.html
```

Open it from disk, or copy the directory to any static host, GitHub Pages included.

### Other tasks

The other everyday tasks are one command each:

```sh
# Import a JSON array of objects
graydex import records records.json

# Import a CSV with no header row, its columns in schema order
graydex import records records.csv --no-header

# Export one collection to CSV or JSON, by default to <collection>.csv or .json
graydex export csv records --output records-export.csv
graydex export json records

# Put only some collections on the page
graydex export web --collections records,comics

# Show identical items as one row, adding up their quantity
graydex export web --summarise

# List your collections
graydex schema list

# Query a collection with any SQLite tool
sqlite3 ~/.graydex/records/records.db "SELECT artist, title FROM records ORDER BY artist;"
```

Run `graydex --help` for every command and flag. `--verbose` reports what a command is doing.

## Configuration

Each collection is a directory under `~/.graydex`, holding its `schema.toml` and its database, `records.db` for the schema above. The database has one table, named after the collection, and graydex manages only its `id` column. An unknown key in a schema is an error, so a misspelled `id_feilds` fails validation rather than turning ids off.

Import rejects a value that does not match its field's type. Type irregular data as `string` rather than lose rows. An issue number like `4 (204)` will not parse as `int`, and a date written `YYYY-MM` will not parse as `date`. A `bool` takes `true`, `yes`, `1` or `y`, and their opposites.

`web = false` keeps a field off the web page. Prices, suppliers and order numbers often belong in the database but not in what you share.

Without `id_fields`, every import gives each row a random id, so importing a file twice duplicates it. With it, the id is a UUID made from those fields' values, and a row whose id is already stored is skipped. Import never updates a row. To apply edits in bulk, delete the database and import again. `--id` overrides `id_fields` for one import.

`id_strategy = "composite"` makes the id from a readable key, the values joined with `_`, such as `AZEROTH_001_orig`. You can document that key and rebuild it outside graydex. Use it only when the values cannot contain `_`, because `["x_y", "z"]` and `["x", "y_z"]` make the same key, and the second row is skipped as a duplicate. The default, `hash`, has no such limit.

A field added to a schema becomes a column at the next import or export. Renaming a field or changing its type is not migrated, so make that change in SQLite yourself.

[`examples/`](examples/) holds three working schemas to copy to `~/.graydex/<name>/schema.toml`:

- [`comics.toml`](examples/comics.toml): one row per comic, with irregular real-world data typed as `string`.
- [`wow-tcg-singles.toml`](examples/wow-tcg-singles.toml): a checklist of cards, with composite ids, and `quantity` defaulting to 0 so an imported set starts as a want list.
- [`wow-tcg-sealed.toml`](examples/wow-tcg-sealed.toml): a log of purchases, with `order_id` in `id_fields` so a repeat purchase stays distinct, and prices kept off the web page.

The two card schemas are opposites. A checklist says which items you still need, and a purchase log says what they cost. Choosing between the two is the main decision in writing a schema.

## Development

graydex needs the Go version named in `go.mod`. `make help` lists every target. Before you push, run everything CI runs:

```sh
make ci
```

`make check_embed` checks that the embedded web page templates render, and `make build` writes `dist/graydex`.
