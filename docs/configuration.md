# Configuration

GitVitals reads `.gitvitals.yml` from the repository root, or the file passed with `--config` (which must exist). Values
are layered:

**CLI flags > config file > built-in defaults**. Unknown keys are rejected, and all validation errors are reported
together with their field path.

Run `gitvitals config show` to see the effective configuration.

## Reference

| Key                            | Type   | Default                             | Notes                                   |
|--------------------------------|--------|-------------------------------------|-----------------------------------------|
| `version`                      | int    | `1`                                 | Only `1` is supported                   |
| `analysis.workers`             | int    | CPUs, capped at 8                   | Must be ≥ 1                             |
| `rules.<ID>.enabled`           | bool   | `true`                              | Disabled rules produce no findings      |
| `rules.<ID>.severity`          | string | per rule                            | Overrides the rule's severity           |
| `rules.GV001.max_file_size_mb` | number | `10`                                | Must be > 0                             |
| `reporting.format`             | string | `terminal`                          | `terminal` or `json`                    |
| `reporting.min_severity`       | string | `info`                              | Display filter only                     |
| `reporting.no_color`           | bool   | `false`                             | `NO_COLOR` env var also disables colour |
| `ci.enabled`                   | bool   | `false`                             | Enables exit code 2                     |
| `ci.fail_on`                   | string | `high`                              | Threshold severity                      |
| `exclusions.paths`             | list   | `vendor/`, `node_modules/`, `.git/` | See below                               |

Setting `rules.<ID>` to a partial block (for example only `severity`) keeps the other defaults for that rule.

## Flag mapping

| Flag         | Key                                        |
|--------------|--------------------------------------------|
| `--format`   | `reporting.format`                         |
| `--severity` | `reporting.min_severity`                   |
| `--no-color` | `reporting.no_color`                       |
| `--ci`       | `ci.enabled`                               |
| `--fail-on`  | `ci.fail_on` (and sets `ci.enabled: true`) |

## Exclusions

Patterns are repo-relative and use `/` (backslashes are converted).

| Pattern         | Matches                                               |
|-----------------|-------------------------------------------------------|
| `dist/`         | Everything under `dist`                               |
| `a/b.txt`       | That path, or everything under it if it's a directory |
| `*.log`         | Any file with a matching base name, in any directory  |
| `docs/**/*.png` | `**` matches zero or more directories                 |

Patterns may not escape the repository (`../x` is rejected). Exclusions apply to GV001 and GV002. They don't hide root
files from GV003–GV005: excluding `README.md` doesn't make it missing.

## Example

See [`.gitvitals.example.yml`](../.gitvitals.example.yml).