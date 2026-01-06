package main

func knightMoves(pos Square, b Board, ctx MoveCtx) []Square {
	r, c := b.IndexToRC(pos)

	deltas := []Delta{
		{2, 1}, {2, -1}, {-2, 1}, {-2, -1},
		{1, 2}, {1, -2}, {-1, 2}, {-1, -2},
	}

	moves := make([]Square, 0, len(deltas))
	for _, d := range deltas {
		nr, nc := r+d.DR, c+d.DC
		if !b.IsOnBoard(nr, nc) {
			continue
		}
		to := b.RCToIndex(nr, nc)
		moves = append(moves, Square(to))
	}

	return moves

}
