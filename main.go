package tictactoe

import "errors"

var (
	ErrOutOfBoundsX     = errors.New("fuera del eje X")
	ErrOutOfBoundsY     = errors.New("fuera del eje Y")
	ErrPositionOccupied = errors.New("posicion ya ocupada")
)

type Game struct {
	board      [3][3]string
	lastPlayer string
}

func NewGame() *Game {
	return &Game{
		lastPlayer: "+",
	}
}

func (g *Game) Play(x, y int) error {
	if x < 0 || x > 2 {
		return ErrOutOfBoundsX
	}
	if y < 0 || y > 2 {
		return ErrOutOfBoundsY
	}
	if g.board[x][y] != "" {
		return ErrPositionOccupied
	}
	next := g.Siguiente()
	g.board[x][y] = next
	g.lastPlayer = next
	return nil
}

func (g *Game) Siguiente() string {
	if g.lastPlayer == "+" {
		return "X"
	}
	return "+"
}
