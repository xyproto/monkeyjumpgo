package main

import "testing"

func TestLastMoveMarker(t *testing.T) {
	gtp, err := NewGTP("gnugo --mode gtp")
	if err != nil {
		t.Skipf("gnugo not available: %v", err)
	}
	defer gtp.Close()

	b := NewBoard(9, gtp)
	b.ToggleBlack()
	if !b.hasLast {
		t.Fatal("no last move after placing a stone")
	}
	b.EngineCh <- engineResult{Color: White, Move: "D4"}
	b.Clear()
	if b.hasLast {
		t.Error("the last move is still marked after clearing the board")
	}
	if b.ApplyEngineMove() || len(b.Stones) != 0 {
		t.Error("a move from the previous game was placed on the cleared board")
	}

	b.ToggleBlack()
	b.Undo()
	if b.hasLast {
		t.Error("the last move is still marked after undoing it")
	}
}
