# simblob

> ⚠️ **_NOTE:_** This tool is not designed for parallel operations.


"Simple blob store" using the local directory tree (local or mounted) and a SQLite catalog.

⚠️ This is a learning project for myself. Feel free to reference. **Use at your own discretion.**

## Contents

- [How it works](#how-it-works)
- [Configuring](#configuring)
- [CLI](#cli)
  - [upload](#upload)
  - [delete](#delete)
  - [download](#download)
  - [search](#search)
  - [cleanup](#cleanup)
  - [promote](#promote)
  - [Filters](#filters)
- [Building](#building)
  - [Other platforms](#other-platforms)
- [Contributing](CONTRIBUTING.md)
- [License](LICENSE)

# How it works

Files are copied into hash-named, partitioned directories and recorded in the database. **Blobs are not packed or compressed.**

# Configuring

Profiles/configuration is stored under `/etc/simblob`. Running for the first time creates `/etc/simblob/default.json` with the following contents:
```json
{
  "fsRoot": "~/.simblob/store",
  "dbPath": "~/.simblob/simblob.db",
  "defaultExpiryOffset": 604800
}
```

This is all the options available for configuration. You can copy this as a template for custom configs.

- `fsRoot` - Root directory for blob data
- `dbPath` - Filepath to a SQLite database
- `defaultExpiryOffset` - Seconds added to `CreatedTimestamp` to set `ExpiryTimestamp` on upload. `604800` is 7 days. Omit the field to use that default. `0` sets expiry equal to the creation time.

You may need to initially create the config directory, even if you intend to store your configs elsewhere. If encountering issues automatically generating the config store, run the following:
```bash
sudo mkdir -p /etc/simblob
sudo chown "$USER" /etc/simblob
```

# CLI

```text
simblob [--profile name|path] <upload|delete|download|search|cleanup|promote> [options]
```

Examples:
```bash
simblob upload --target ./some-directory --name example
simblob --profile path/to/some/config search
simblob --profile default download --name example --dest ./out
```

`--profile` goes before the subcommand.

- Omitted, or `default`: `/etc/simblob/default.json`
- A bare name such as `personal`: `/etc/simblob/personal.json`
- A path (`./local.json`, `/abs/profile.json`, `~/profile.json`): that file

Deletes, downloads, and uploads that would overwrite ask for `Y` unless `--force` is set.

## upload

```text
simblob upload --target path --name label [--force] [--no-expire]
```

Copies `path` into the store and inserts a row. `--force` overwrites an existing blob with the same hash. Expiry is `CreatedTimestamp` plus the profile `defaultExpiryOffset`. `--no-expire` stores `ExpiryTimestamp` as `0`.

## delete

```text
simblob delete [filters] [--hard] [--wipe-all] [--force]
```

Sets `IsActive` to false on matching rows. `--hard` also removes those rows and their blob directories. An empty filter is refused unless `--wipe-all` is set, which deletes every row and the store directory.

## download

```text
simblob download [filters] [--dest path] [--unpack] [--all] [--force]
```

Copies each match to `dest/<hash>/`. `--dest` defaults to the current directory. `--unpack` copies the files inside the blob directory into `dest` itself. An empty filter is refused unless `--all` is set.

## search

```text
simblob search [filters]
```

Prints matching rows as a table. Timestamps are UTC. Expiry `0` is shown as `never`.

## cleanup

```text
simblob cleanup [--deactivate-expired] [--remove-untracked] [--remove-orphans] [--hard-delete-inactive] [--force]
```

- `--deactivate-expired` sets `IsActive=false` on rows whose expiry is at or before now, before the other steps
- `--remove-untracked` deletes blob directories whose hash is not in the database
- `--remove-orphans` deletes database rows whose blob directory is missing
- `--hard-delete-inactive` removes inactive rows and their directories

## promote

```text
simblob promote [filters] [--force]
```

Sets `ExpiryTimestamp` to `0` on matching rows so they do not expire.

## Filters

Used by `delete`, `download`, `search`, and `promote`. Repeat `--hash` and `--name` to match any of the given values. Other fields narrow the match.

```text
--hash hex            SHA-256, repeatable
--name string         repeatable
--min-size n          --max-size n          size in MB
--min-created t       --max-created t
--min-accessed t      --max-accessed t
--min-expiry t        --max-expiry t
--active true|false
```

A time is unix seconds or RFC3339 (`2026-01-02T15:04:05Z`).

# Building

You need Go (see `go.mod`) and a C compiler. `github.com/mattn/go-sqlite3` uses cgo, so use environment variable `CGO_ENABLED=1`. Builds end up in `build/`.

(Recommended) Using `make`:

```bash
make build
```

`make clean` removes the `build/` directory.

Using `go`:
```bash
mkdir -p build
CGO_ENABLED=1 go build -o build/simblob .
```

## Other platforms

`go tool dist list` prints the `GOOS`/`GOARCH` pairs Go knows about. A cross build still needs cgo: set `CC` to a C compiler for that target.

```bash
go tool dist list # Take linux/arm64 for example. Assume we have aarch64-linux-gnu-gcc installed

# (Recommended) Using make
make build GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc

# OR using Go directly
mkdir -p build
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc go build -o build/simblob .
```