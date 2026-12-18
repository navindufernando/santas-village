# Santa's Village

A festive animated village rendered in your terminal, with falling snow, a
Christmas tree, Santa's flight, and present deliveries.

## Requirements

- Go 1.27.5 or later
- A terminal with ANSI color support

## Run

```sh
go run ./cmd/santas-village
```

Press `Ctrl+C` to exit. To play the built-in tune:

```sh
go run ./cmd/santas-village --music jingle
```

Or pass an MP3, M4A, or WAV file:

```sh
go run ./cmd/santas-village --music ./path/to/music.mp3
```

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--cols` | terminal width | Set the display width in characters |
| `--rows` | terminal height | Set the display height in characters |
| `--256` | `false` | Use the 256-color palette |
| `--snow` | `1` | Set the amount of falling snow |
| `--seed` | random | Set a seed for a repeatable village |
| `--music` | none | Repeat `jingle` or an audio file while running |

Show all flags with `go run ./cmd/santas-village --help`.

## Test

```sh
go test ./...
```
