package main

const (
	Empty  PieceID = 0
	Pawn   PieceID = 1
	Knight PieceID = 2
)

type PieceID uint8

type PieceDef struct {
	Name  string
	ID    PieceID
	Steps []Delta
	Gen   MoveGen
}

type Delta struct{ DR, DC int }

type MoveGen func(pos Square, b Board, ctx MoveCtx) []Square

type MoveCtx struct {
}

var pieceDefs = map[PieceID]PieceDef{
	Knight: {
		Name: "Knight",
		ID:   Knight,
		Gen:  knightMoves,
	},
}
