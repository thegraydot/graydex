# Changelog

## 0.1.0 - 2026-08-15

### Added

- Schema-driven collections defined in TOML, stored as SQLite
- Automatic additive schema migrations on field addition
- CSV import with header auto-detection
- JSON import from an array of objects
- All-or-nothing import validation: any invalid row aborts the whole import
- Deterministic UUIDs derived from schema id_fields, making re-imports idempotent
- Export to CSV, JSON, and a self-contained static web site
- Schema init, list, and validate subcommands
- Example schemas for comics, TCG singles, and TCG sealed product
