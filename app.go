package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// App ties everything together: window, renderer, board, GTP engine.
type App struct {
	window   *Window
	renderer *Renderer
	board    *Board
	gtp      *GTP
	br       *BoardRenderer
	kb       *Keybindings
	help     *helpPanel
	size     int
	thinking bool
	spun     time.Time
}

func NewApp(boardSize int, filename string, winSize int, tiny bool) (*App, error) {
	if err := sdlInit(); err != nil {
		return nil, err
	}
	if h := usableHeight(); h > 0 && !tiny {
		if boardSize == 19 {
			winSize = h * 4 / 5
		}
		winSize = min(winSize, h*9/10)
	}

	title := "Monkeyjump Go"
	if filename != "" {
		title += " - " + filepath.Base(filename)
	}

	win, err := createWindow(title, winSize, winSize)
	if err != nil {
		sdlQuit()
		return nil, err
	}

	ren, err := createRenderer(win, winSize)
	if err != nil {
		win.Destroy()
		sdlQuit()
		return nil, err
	}

	// Read GnuGo command from config
	gtpCmd := "gnugo --mode gtp"
	confPath := dataPath("conf", "gnugocmd.conf")
	if data, err := os.ReadFile(confPath); err == nil {
		cmd := strings.TrimSpace(string(data))
		if cmd != "" {
			gtpCmd = cmd
		}
	}

	gtp, err := NewGTP(gtpCmd)
	if err != nil {
		ren.Destroy()
		win.Destroy()
		sdlQuit()
		return nil, fmt.Errorf("starting GTP engine: %w", err)
	}

	board := NewBoard(boardSize, gtp)

	// Read theme from config
	themeDir := dataPath("themes", "uligo")
	themeConfPath := dataPath("conf", "theme.conf")
	if data, err := os.ReadFile(themeConfPath); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				themeDir = dataPath("themes", line)
				break
			}
		}
	}

	br, err := NewBoardRenderer(ren, boardSize, winSize, winSize, themeDir, tiny)
	if err != nil {
		gtp.Close()
		ren.Destroy()
		win.Destroy()
		sdlQuit()
		return nil, err
	}

	app := &App{
		window:   win,
		renderer: ren,
		board:    board,
		gtp:      gtp,
		br:       br,
		kb:       LoadKeybindings(dataPath("conf")),
		help:     newHelpPanel(dataPath("conf", "keybindings.conf"), winSize),
		size:     winSize,
	}
	br.overlay = func(r *Renderer) {
		drawStatus(r, winSize, winSize, app.help.scale)
		app.help.draw(r)
	}

	// Load SGF if provided
	if filename != "" {
		if err := board.LoadSGF(filename); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to load SGF: %v\n", err)
		}
	}

	// Ensure the window is visible and has an initial frame committed.
	// On Wayland/Sway, the compositor won't map the window until a buffer is presented.
	ren.SetDrawColor(0, 0, 0, 255)
	ren.Clear()
	ren.Present()
	win.Show()

	return app, nil
}

func (a *App) Destroy() {
	a.br.Destroy()
	a.gtp.Close()
	a.renderer.Destroy()
	a.window.Destroy()
	sdlQuit()
}

func (a *App) Run() {
	a.br.Draw(a.board)

	needsRedraw := false
	running := true
	for running {
		// Check if engine has finished thinking
		if a.board.ApplyEngineMove() {
			needsRedraw = true
		}
		if statusExpired() {
			needsRedraw = true
		}
		if thinking := a.board.EngineThinking(); thinking != a.thinking {
			a.thinking = thinking
			a.br.thinking = thinking
			needsRedraw = true
		}
		if a.thinking && time.Since(a.spun) >= 40*time.Millisecond {
			a.spun = time.Now()
			needsRedraw = true
		}

		// Drain all pending events
		for {
			ev, ok := pollEvent(a.renderer)
			if !ok {
				break
			}
			if a.processEvent(ev, &needsRedraw) {
				running = false
				break
			}
		}

		if needsRedraw {
			a.br.Draw(a.board)
			needsRedraw = false
		}

		// Small sleep to avoid burning CPU. Short enough to stay responsive.
		sdlDelay(8)
	}
}

// processEvent handles a single event. Returns true if the app should quit.
func (a *App) processEvent(ev Event, needsRedraw *bool) bool {
	switch ev.Type {
	case EventQuit:
		return true

	case EventKeyDown:
		*needsRedraw = true
		if a.help.open {
			a.help.open = false
			return false
		}
		if _, bound := a.kb.Keys[ev.Key]; !bound && ev.Key == keyNameToScancode["h"] {
			a.help.open = true
			return false
		}
		if a.handleKey(ev.Key) {
			return true
		}

	case EventMouseButtonDown:
		if a.help.hit(ev.MouseX, ev.MouseY) || a.help.open {
			a.help.open = !a.help.open
			*needsRedraw = true
			return false
		}
		if ev.MouseX >= float32(a.size) {
			return false
		}
		x, y := a.br.ScreenToBoard(ev.MouseX, ev.MouseY)
		a.board.CursorX = x
		a.board.CursorY = y
		if binding, ok := a.kb.Mouse[ev.Button]; ok {
			if a.ExecuteBinding(binding, func() { a.br.Draw(a.board) }) {
				return true
			}
		}
		*needsRedraw = true

	case EventMouseMotion:
		if ev.MouseX >= float32(a.size) {
			return false
		}
		x, y := a.br.ScreenToBoard(ev.MouseX, ev.MouseY)
		if x != a.board.CursorX || y != a.board.CursorY {
			a.board.CursorX = x
			a.board.CursorY = y
			*needsRedraw = true
		}

	case EventWindowEnter:
		x, y := a.br.ScreenToBoard(ev.MouseX, ev.MouseY)
		a.board.CursorX = x
		a.board.CursorY = y
		*needsRedraw = true
	}
	return false
}

// handleKey processes a key press. Returns true if the app should quit.
func (a *App) handleKey(scancode int) bool {
	if binding, ok := a.kb.Keys[scancode]; ok {
		return a.ExecuteBinding(binding, func() { a.br.Draw(a.board) })
	}
	return false
}
