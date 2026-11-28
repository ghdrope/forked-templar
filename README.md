# forked-templar

A maintained fork of [Templar](https://github.com/romosch/templar) by Nicolas Morew: a templating engine for whole directories, built on Go's `text/template` and [Sprig](https://masterminds.github.io/sprig).

## About this fork

I use Templar in deployment pipelines, so I took over its maintenance here. Compared to the original:

- Upgraded Go and moved the CLI to [cobra](https://github.com/spf13/cobra), with `render` and `version` subcommands
- Added unit tests across the render, tome and values packages
- Fixed option, sub-tome and values parsing
- Added CI with linting, CodeQL and govulncheck, using [templates-ci](https://github.com/ghdrope/templates-ci)
- Publishes release binaries and multi-arch container images

The template syntax and `.tome.yaml` format are unchanged, so existing templates work as before.

## Installation

Download a binary from [Releases](https://github.com/ghdrope/forked-templar/releases), or use the container image:

```bash
docker run --rm -v "$PWD:/work" -w /work ghcr.io/ghdrope/forked-templar:latest templar render -o out templates/
```

Or build it from source:

```bash
git clone https://github.com/ghdrope/forked-templar.git
cd forked-templar
go build -o templar ./cmd
```

## Usage

```bash
templar render [options] <input dir/file>
templar version [--short]
```

### Options

| Flag | Description |
| --- | --- |
| `-o`, `--out` | Output directory (default: standard output) |
| `-v`, `--values` | Values YAML file (can be repeated) |
| `-s`, `--set` | Set a value as `key=value` (can be repeated) |
| `-i`, `--include` | Glob pattern of files to include (can be repeated) |
| `-e`, `--exclude` | Glob pattern of files to exclude (can be repeated) |
| `-t`, `--temp` | Glob pattern of files to template; others are copied as-is (mutually exclusive with `--copy`) |
| `-c`, `--copy` | Glob pattern of files to copy without templating (can be repeated) |
| `-r`, `--strip` | Suffix to strip from output filenames (can be repeated) |
| `-m`, `--mode` | File mode for created files (octal or symbolic) |
| `-S`, `--strict` | Fail on missing values |
| `-F`, `--force` | Overwrite existing files without asking |
| `-d`, `--dry-run` | Show what would be written, without writing |
| `-D`, `--verbose` | Verbose logging |

## Tomes

A tome is a `.tome.yaml` file placed in a template directory. It tells Templar how to render that directory and where to write the output, so one template directory can produce one, many or differently customised outputs.

Tomes are templates themselves: they are rendered with the same values before being read, so they can use variables, conditions and Sprig functions.

A `.tome.yaml` holds a single tome or a list of them:

| Property | Type | Description | Default |
| --- | --- | --- | --- |
| `mode` | `string` | File mode (octal or symbolic) for rendered files | Same as template |
| `target` | `string` | Target directory (relative or absolute) | Same as template |
| `strip` | `string` | Suffix to strip from output filenames | None |
| `include` | `[]string` | Glob patterns of files to include | All |
| `exclude` | `[]string` | Glob patterns of files to exclude | None |
| `copy` | `[]string` | Glob patterns of files to copy without templating | None |
| `temp` | `[]string` | Glob patterns of files to template; others are copied | All |
| `values` | `map[string]` | Default values, overridden by higher-level values | None |

File names, directory names and symbolic links (names and targets) are templated too.

## Template functions

All [Sprig](https://masterminds.github.io/sprig) functions, plus:

| Function | Description |
| --- | --- |
| `include` | Inserts another file, rendered with the same values |
| `seq` | Returns a slice of integers (Sprig's `seq` returns a string) |
| `toYaml` / `fromYaml` | Converts to and from YAML |
| `toJson` / `fromJson` | Converts to and from JSON |
| `toToml` / `fromToml` | Converts to and from TOML |
| `required` | Fails if the value is not set |

## License

MIT, as in the original project. See [LICENSE](LICENSE).
