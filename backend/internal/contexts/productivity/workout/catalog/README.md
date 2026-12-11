# Exercise catalog

`catalog.json` is the bundled, read-only exercise catalog used by the workout
routine editor for exercise name suggestions. It is embedded into the Go binary
with `//go:embed`, so neither the build nor the running application needs an
external API or network access to provide suggestions.

## Source and license

- Source: [yuhonas/free-exercise-db](https://github.com/yuhonas/free-exercise-db)
- Upstream license: [Unlicense](https://unlicense.org/) (public domain)
- Snapshot: 2026-12-11

The upstream dataset contains 880 exercises. This repository ships a curated
subset of 134 common strength and cardio movements, with:

- curated English and Brazilian Portuguese display names;
- English and Portuguese aliases for search;
- normalized equipment values (`body only` becomes `bodyweight`, `kettlebells`
  becomes `kettlebell`, etc.);
- a product-level `movement_pattern` taxonomy and source `primary_muscles`.

Every entry keeps the upstream `source_id` so it can be traced back to the
free-exercise-db snapshot. Images and instructions are intentionally not copied
or served.

The catalog is generated offline and committed. To update it, replace the
snapshot input, regenerate the JSON from a reviewed source-ID list, and keep the
source attribution and license notice above in sync.
