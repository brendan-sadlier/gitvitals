# GitVitals

GitVitals checks the health of a Git repository and reports hygiene problems such as large tracked files, committed
`.env` files and missing project files. It is **read-only**: it never modifies your repository, index or history.

## Install

```sh
go install github.com/brendan-sadlier/gitvitals/cmd/gitvitals@latest
```

Or download a binary for Linux, macOS or Windows (amd64/arm64) from
the [releases](https://github.com/brendan-sadlier/gitvitals/releases) page. GitVitals requires `git` on your `PATH`.

## Usage

```sh
gitvitals analyse [path]          # run every enabled scanner (alias: analyze)
gitvitals hygiene [path]          # run only hygiene scanners
gitvitals init [dir] [--force]    # write a default .gitvitals.yml
gitvitals config show [path]      # print the effective configuration
gitvitals version
```

### Global Flags

| Flag                         | Description                                                    |
|------------------------------|----------------------------------------------------------------|
| `--config <file>`            | Config file (default: `<repo root>/.gitvitals.yml` if present) |
| `--format terminal \| json ` | Output format                                                  |
| `--severity <level>`         | Hide findings below this level (**display only**)              |
| `--no-color`                 | Disable colour (also honours `NO_COLOR`)                       |
| `--cli`                      | Exit 2 if any fining is at or above the CI threshold           |
| `--fail-on <level>`          | CI threshold (default: `high`); **implies `--ci`**             |

**Severity Levels**: `info`, `low`, `medium`, `high`, `critical`.

**Precedence**: flags > config file > defaults. For example, `--severity` overrides the config file.

### CI Example

```yaml
- run: go install github.com/brendan-sadlier/gitvitals/cmd/gitvitals@latest
- run: gitvitals analyse . --fail-on high --format json > gitvitals.json
```

## Exit Codes

| Code | Meaning                                                                |
|-----:|:-----------------------------------------------------------------------|
|  `0` | Analysis completed without threshold violations                        |
|  `1` | Analysis failed (not a repo, invalid config, scanner error, cancelled) |
|  `2` | CI mode and at least one finding is at or abobe `fail_on`              |

`--severity` never changes the exit code; the threshold checks every finding.

## Rules

| Rule                         | Default | Check                                                                 |
|------------------------------|---------|-----------------------------------------------------------------------|
| [GV001](docs/rules.md#gv001) | medium  | Tracked file larger than `max_file_size_mb` (default 10)              |
| [GV002](docs/rules.md#gv002) | high    | Tracked `.env` / `.env.*` (except `.example`, `.sample`, `.template`) |
| [GV003](docs/rules.md#gv003) | low     | No `README*` at the repo root                                         |
| [GV004](docs/rules.md#gv004) | low     | No `LICENSE*`, `LICENCE*` or `COPYING*` at the repo root              |
| [GV005](docs/rules.md#gv005) | medium  | No `.gitignore` at the repo root                                      |

GitVitals never reads file contents for these rules and never prints secrets.

## JSON output

`--format json` emits a versioned document (`"schema_version": "1"`) with `repository`, `branch`, `duration_ms`,
`summary`, `findings` and `errors`. Arrays are always present (never `null`), and findings are sorted deterministically.

## Configuration

See [docs/configuration.md](docs/configuration.md) and
[.gitvitals.example.yml](.gitvitals.example.yml).

## Licence

[MIT](LICENSE)