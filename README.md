# Monkeyjump Go

A Go port of [Monkeyjump](https://github.com/xyproto/monkeyjump) — a small program for playing Go against GNU Go in a compact window.

Uses SDL3 for rendering and communicates with GNU Go (or any GTP-compatible engine) via the Go Text Protocol.

## Requirements

- SDL3 and SDL3_image development libraries
- GNU Go (or another GTP-compatible Go engine)
- Go 1.22+

### Fedora

```sh
sudo dnf install SDL3-devel SDL3_image-devel gnugo
```

### Ubuntu/Debian

```sh
sudo apt install libsdl3-dev libsdl3-image-dev gnugo
```

## Build

```sh
go build
```

## Run

```sh
./monkeyjump        # default 9x9 board
./monkeyjump 19     # 19x19 board
./monkeyjump game.sgf  # load an SGF file
```

## Keybindings

| Key | Action |
|-----|--------|
| Arrow keys | Move cursor |
| Space | Play black + GnuGo responds as white |
| Tab | Pretty move as white |
| Return | Ask GnuGo to play white |
| m | Ask GnuGo to play black |
| w | Place white stone (no response) |
| b | Place black stone (no response) |
| u | Undo |
| a | Pass (black) |
| z | Pass (white) |
| g | Go to the last move |
| e | Estimate score |
| f | Final score |
| n | Step forward (saved game) |
| o | Step back (saved game) |
| p | Pretty move as black, GnuGo answers |
| s | Save SGF |
| l | Reload SGF |
| i | Toggle illegal moves |
| c | GTP console |
| t | Fast GnuGo (5 s per game) |
| y | Play 100 auto-moves |
| Numpad 1-9 | Jump to board positions |
| Numpad 0 | Set level 0 |
| 1-9, 0 | Set GnuGo level (0=level 10) |
| F1 | GnuGo version |
| F12 | Save screenshot (BMP) |
| Backspace | Clear board |
| q / Escape | Quit |

### Mouse

| Button | Action |
|--------|--------|
| Left click | Play black at position |
| Middle click | New game as black |
| Right click | Show status (score + level) |

## Configuration

- `conf/gnugocmd.conf` — GTP engine command (default: `gnugo --mode gtp`)
- `conf/theme.conf` — Theme name (default: `uligo`)
- `conf/keybindings.conf` — Keybinding reference (read-only)
- `themes/` — Board and stone images (uligo, plain, spreadsheet)

## Themes

Three themes are included:

- **uligo** — Wooden board with realistic stones
- **plain** — Simple flat design
- **spreadsheet** — Minimalist grid style

## General

* License: GPL-2.0
* Version: 1.0.5
