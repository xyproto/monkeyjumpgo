package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

const (
	defaultBoardSize = 9
	defaultWinSize   = 512
	version          = "1.0.5"
)

func init() {
	// SDL requires all calls to happen from the same OS thread.
	runtime.LockOSThread()
}

func main() {
	boardSize := defaultBoardSize
	winSize := defaultWinSize
	tiny := false
	var filename string

	for _, arg := range os.Args[1:] {
		switch arg {
		case "--help", "-h":
			fmt.Print(`Monkeyjump Go - Play Go against GNU Go

Usage:
  monkeyjump [OPTIONS] [BOARD_SIZE | SGF_FILE]

Options:
  --help, -h       Show this help message
  --version, -v    Show version information
  --tiny           Render at 1/10th size (tiny window)

Arguments:
  BOARD_SIZE       Board size (9, 13, or 19; default: 9)
  SGF_FILE         Load an SGF file

Keybindings:
  Arrow keys       Move cursor
  Space            Play black + GnuGo responds as white
  Tab              Pretty move as white
  Return           Ask GnuGo to play white
  m                Ask GnuGo to play black
  w/b              Place white/black stone (no engine response)
  u                Undo
  a/z              Pass (black/white)
  g                Go to the last move
  e/f              Estimate / final score
  n/o              Step forward / back (saved game)
  p                Pretty move as black, GnuGo answers
  s                Save SGF
  l                Reload SGF
  i                Toggle illegal moves
  t                Fast GnuGo (5 s per game)
  y                Play 100 auto-moves
  Numpad 1-9       Jump to board positions
  1-9, 0           Set GnuGo level (0 = level 10)
  F1               GnuGo version
  F12              Save screenshot (BMP)
  Backspace        Clear board
  q / Escape       Quit

Mouse:
  Left click       Play black at cursor
  Middle click     New game as black
  Right click      Show status (score + level)

Configuration:
  conf/gnugocmd.conf       GTP engine command
  conf/theme.conf          Theme directory name
  conf/keybindings.conf    Keybinding reference
`)
			os.Exit(0)
		case "--version", "-v":
			fmt.Printf("monkeyjump %s\n", version)
			os.Exit(0)
		case "--tiny":
			winSize = 100
			tiny = true
		default:
			if n, err := strconv.Atoi(arg); err == nil {
				boardSize = n
			} else {
				filename = arg
			}
		}
	}

	if filename != "" {
		data, err := os.ReadFile(filename)
		if err == nil {
			s := string(data)
			switch {
			case strings.Contains(s, "SZ[9]"):
				boardSize = 9
			case strings.Contains(s, "SZ[13]"):
				boardSize = 13
			case strings.Contains(s, "SZ[19]"):
				boardSize = 19
			}
		}
	}

	app, err := NewApp(boardSize, filename, winSize, tiny)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer app.Destroy()

	app.Run()
}
