# goshelf

A clean, fast terminal UI for exploring [pkg.go.dev](https://pkg.go.dev). Search Go packages and browse their symbols, versions, imports, importers, and known vulnerabilities without leaving your terminal.

> pkg.go.dev is the Go community's library; **goshelf** is how you walk its shelves.

goshelf uses the official [pkg.go.dev v1beta JSON API](https://pkg.go.dev/v1beta/api) with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

![goshelf screenshot](docs/screenshot.png)

Search results keep the relevance order returned by pkg.go.dev. Selecting a result opens six tabs: **Overview** for package and module metadata, **Symbols** for exported declarations, **Versions** for tagged releases, **Imports** for direct dependencies, **Imported By** for known importers, and **Vulns** for Go vulnerability records.

Tabs load on demand and cache responses for each package, so revisiting a tab avoids another request. Colors adapt to light and dark terminal backgrounds, and the panes reflow when the terminal is resized, including an 80x24 window. List views currently stop after the first API page.

## Build and develop

Requires Go 1.24.2 or later.

```sh
git clone https://github.com/codycody31/goshelf.git
cd goshelf
make build
```

The build writes `./goshelf`. The equivalent Go command is:

```sh
go build -o goshelf .
```

The Nix development shell includes Go, `gotools`, `golangci-lint`, and `nixfmt`:

```sh
nix develop
```

Run `make demo` to build goshelf and start it against the bundled mock API. Set `GOSHELF_API_BASE` to use another compatible endpoint; the default is `https://pkg.go.dev/v1beta`.

## Use

```sh
./goshelf              # start with an empty search
./goshelf yaml         # start searching for "yaml" immediately
```

| Key                            | Action                                         |
| ------------------------------ | ---------------------------------------------- |
| `/`                            | focus the search box                           |
| `enter`                        | search / open the selected package             |
| `↑ ↓` or `j k`                 | move through results, scroll the detail pane   |
| `tab`                          | advance focus or move to the next detail tab   |
| `h l`, `[ ]`                   | move between detail tabs                       |
| `1` to `6`                     | jump straight to a tab                         |
| `g` / `G`                      | top / bottom                                   |
| `o`                            | open the package on pkg.go.dev in your browser |
| `r`                            | refresh the current tab                        |
| `?`                            | toggle help                                    |
| `q` outside search or `ctrl+c` | quit                                           |

The mouse wheel scrolls the detail pane.
