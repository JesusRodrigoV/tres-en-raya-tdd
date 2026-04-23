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

func (g *Game) Ganar() string {
	for i := 0; i < 3; i++ {
		if g.board[i][0] != "" && g.board[i][0] == g.board[i][1] && g.board[i][1] == g.board[i][2] {
			return g.board[i][0]
		}
	}

	for i := 0; i < 3; i++ {
		if g.board[0][i] != "" && g.board[0][i] == g.board[1][i] && g.board[1][i] == g.board[2][i] {
			return g.board[0][i]
		}
	}

	if g.board[0][0] != "" && g.board[0][0] == g.board[1][1] && g.board[1][1] == g.board[2][2] {
		return g.board[0][0]
	}

	if g.board[0][2] != "" && g.board[0][2] == g.board[1][1] && g.board[1][1] == g.board[2][0] {
		return g.board[0][2]
	}

	return ""
}
