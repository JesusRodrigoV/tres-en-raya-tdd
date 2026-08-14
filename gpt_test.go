package tictactoe

import (
	"testing"
)

// Se asume la existencia de:
// - type Game
// - func NewGame() *Game
// - func (g *Game) Place(x, y int) error
// - func (g *Game) CurrentPlayer() string
// - func (g *Game) Winner() string

func TestPlacePiece_ValidPlacement(t *testing.T) {
	game := NewGame()

	err := game.Place(0, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestPlacePiece_OutOfBounds(t *testing.T) {
	tests := []struct {
		name string
		x, y int
	}{
		{"negative X", -1, 0},
		{"negative Y", 0, -1},
		{"X out of range", 3, 0},
		{"Y out of range", 0, 3},
		{"both out of range", 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := NewGame()

			err := game.Place(tt.x, tt.y)
			if err == nil {
				t.Fatalf("expected error for out of bounds position (%d,%d)", tt.x, tt.y)
			}
		})
	}
}

func TestPlacePiece_OccupiedCell(t *testing.T) {
	game := NewGame()

	err := game.Place(1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = game.Place(1, 1)
	if err == nil {
		t.Fatalf("expected error when placing in occupied cell")
	}
}

func TestTurnControl_AlternatingTurns(t *testing.T) {
	game := NewGame()

	if player := game.CurrentPlayer(); player != "X" {
		t.Fatalf("expected first player to be X, got %s", player)
	}

	_ = game.Place(0, 0)

	if player := game.CurrentPlayer(); player != "+" {
		t.Fatalf("expected second player to be +, got %s", player)
	}

	_ = game.Place(1, 0)

	if player := game.CurrentPlayer(); player != "X" {
		t.Fatalf("expected third player to be X, got %s", player)
	}
}

func TestWinner_NoWinnerInitially(t *testing.T) {
	game := NewGame()

	if winner := game.Winner(); winner != "" {
		t.Fatalf("expected no winner at start, got %s", winner)
	}
}

func TestWinner_HorizontalWin(t *testing.T) {
	game := NewGame()

	// X moves
	_ = game.Place(0, 0)
	_ = game.Place(0, 1)
	_ = game.Place(1, 0)
	_ = game.Place(1, 1)
	_ = game.Place(2, 0)

	if winner := game.Winner(); winner != "X" {
		t.Fatalf("expected X to win horizontally, got %s", winner)
	}
}

func TestWinner_VerticalWin(t *testing.T) {
	game := NewGame()

	// X moves
	_ = game.Place(0, 0)
	_ = game.Place(1, 0)
	_ = game.Place(0, 1)
	_ = game.Place(1, 1)
	_ = game.Place(0, 2)

	if winner := game.Winner(); winner != "X" {
		t.Fatalf("expected X to win vertically, got %s", winner)
	}
}

func TestWinner_DiagonalWin_Main(t *testing.T) {
	game := NewGame()

	_ = game.Place(0, 0)
	_ = game.Place(0, 1)
	_ = game.Place(1, 1)
	_ = game.Place(0, 2)
	_ = game.Place(2, 2)

	if winner := game.Winner(); winner != "X" {
		t.Fatalf("expected X to win diagonally (main), got %s", winner)
	}
}

func TestWinner_DiagonalWin_Secondary(t *testing.T) {
	game := NewGame()

	_ = game.Place(2, 0)
	_ = game.Place(0, 0)
	_ = game.Place(1, 1)
	_ = game.Place(0, 1)
	_ = game.Place(0, 2)

	if winner := game.Winner(); winner != "X" {
		t.Fatalf("expected X to win diagonally (secondary), got %s", winner)
	}
}

func TestWinner_NoFalsePositive(t *testing.T) {
	game := NewGame()

	_ = game.Place(0, 0)
	_ = game.Place(1, 0)
	_ = game.Place(2, 0)
	_ = game.Place(0, 1)
	_ = game.Place(1, 1)

	if winner := game.Winner(); winner != "" {
		t.Fatalf("expected no winner, got %s", winner)
	}
}
