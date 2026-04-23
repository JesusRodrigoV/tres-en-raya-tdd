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
