package main

func main() {
	const BoardWidth = 8

	board := NewBoard(BoardWidth)
	board.SetIndex(Square(1), Knight)
	// board.Print()

	// pos := Square(1)
	// pid := board.At(pos)
	// def, ok := pieceDefs[pid]
	// if !ok {
	// 	fmt.Println("No piece at position")
	// 	return
	// }

	// moves := def.Gen(pos, board, MoveCtx{})
	// fmt.Println("\nKnight moves from", pos, "->", moves)

	// board.PrintASCIIWithMoves(moves)

	initWindow(&board)
}
