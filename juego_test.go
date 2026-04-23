package tictactoe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPiezaFueraDelEjeX(t *testing.T) {
	juego := NewGame()
	err := juego.Play(3, 0)
	assert.Equal(t, ErrOutOfBoundsX, err)
}

func TestPiezaFueraDelEjeY(t *testing.T) {
	juego := NewGame()
	err := juego.Play(0, 3)
	assert.Equal(t, ErrOutOfBoundsY, err)
}

func TestLugarYaOcupado(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	err := juego.Play(0, 0)
	assert.Equal(t, ErrPositionOccupied, err)
}

// Requerimiento 2
func TestPrimerTurnoEsX(t *testing.T) {
	juego := NewGame()
	assert.Equal(t, "X", juego.Siguiente())
}

func TestTurnoDespuesDeXEsMas(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	assert.Equal(t, "+", juego.Siguiente())
}

func TestTurnoDespuesDeMasEsX(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	_ = juego.Play(1, 0)
	assert.Equal(t, "X", juego.Siguiente())
}

// Requerimiento 3
func TestSinGanador(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	assert.Equal(t, "", juego.Ganar())
}

func TestGanadorHorizontal(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	_ = juego.Play(1, 0)
	_ = juego.Play(0, 1)
	_ = juego.Play(1, 1)
	_ = juego.Play(0, 2)
	assert.Equal(t, "X", juego.Ganar())
}

func TestGanadorVertical(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	_ = juego.Play(0, 1)
	_ = juego.Play(1, 0)
	_ = juego.Play(1, 1)
	_ = juego.Play(2, 0)
	assert.Equal(t, "X", juego.Ganar())
}

func TestGanadorDiagonal(t *testing.T) {
	juego := NewGame()
	_ = juego.Play(0, 0)
	_ = juego.Play(0, 1)
	_ = juego.Play(1, 1)
	_ = juego.Play(0, 2)
	_ = juego.Play(2, 2)
	assert.Equal(t, "X", juego.Ganar())
}
