package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

const (
	tileSize = 64
	margin   = 16
)

type Game struct {
	board *Board
}

func initWindow(b *Board) {
	g := &Game{board: b}

	w := margin*2 + tileSize*b.Width
	h := margin*2 + tileSize*b.Width

	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowTitle("Go Chess (Ebiten)")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.board == nil {
		return
	}

	light := color.RGBA{0xEE, 0xEE, 0xEE, 0xFF}
	dark := color.RGBA{0x77, 0x77, 0x77, 0xFF}
	pieceCol := color.RGBA{0x10, 0x10, 0x10, 0xFF}

	for r := 0; r < g.board.Width; r++ {
		for c := 0; c < g.board.Width; c++ {
			x := float64(margin + c*tileSize)
			y := float64(margin + r*tileSize)

			col := light
			if (r+c)%2 == 1 {
				col = dark
			}
			ebitenutil.DrawRect(screen, x, y, float64(tileSize), float64(tileSize), col)

			pos := Square(g.board.RCToIndex(r, c))
			pid := g.board.At(pos)
			if pid != Empty {
				glyph := pieceGlyph(pid)

				// Rough center for basicfont.Face7x13
				tx := margin + c*tileSize + tileSize/2 - 4
				ty := margin + r*tileSize + tileSize/2 + 6
				text.Draw(screen, glyph, basicfont.Face7x13, tx, ty, pieceCol)
			}
		}
	}
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	w := margin*2 + tileSize*g.board.Width
	h := margin*2 + tileSize*g.board.Width
	return w, h
}

func pieceGlyph(pid PieceID) string {
	switch pid {
	case Knight:
		return "N"
	// Add others as you define them (Pawn, Bishop, etc)
	default:
		return "?"
	}
}
