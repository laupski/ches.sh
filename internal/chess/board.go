package chess

type Board struct {
	squares [8][8]*Piece
}

func NewBoard() *Board {
	b := &Board{}
	b.setupPieces()
	return b
}

func (b *Board) setupPieces() {
	backRow := []PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}

	for col := 0; col < 8; col++ {
		b.squares[0][col] = &Piece{Type: backRow[col], Color: Black}
		b.squares[1][col] = &Piece{Type: Pawn, Color: Black}
		b.squares[6][col] = &Piece{Type: Pawn, Color: White}
		b.squares[7][col] = &Piece{Type: backRow[col], Color: White}
	}
}

func (b *Board) At(pos Position) *Piece {
	if !pos.IsValid() {
		return nil
	}
	return b.squares[pos.Row][pos.Col]
}

func (b *Board) Move(from, to Position) {
	piece := b.squares[from.Row][from.Col]
	b.squares[to.Row][to.Col] = piece
	b.squares[from.Row][from.Col] = nil

	// Pawn promotion
	if piece.Type == Pawn && (to.Row == 0 || to.Row == 7) {
		piece.Type = Queen
	}
}

func (b *Board) ValidMoves(from Position) []Position {
	piece := b.At(from)
	if piece == nil {
		return nil
	}

	var moves []Position
	candidates := b.rawMoves(from, piece)

	for _, to := range candidates {
		if b.isLegalMove(from, to, piece.Color) {
			moves = append(moves, to)
		}
	}
	return moves
}

func (b *Board) rawMoves(from Position, piece *Piece) []Position {
	switch piece.Type {
	case Pawn:
		return b.pawnMoves(from, piece.Color)
	case Knight:
		return b.knightMoves(from, piece.Color)
	case Bishop:
		return b.bishopMoves(from, piece.Color)
	case Rook:
		return b.rookMoves(from, piece.Color)
	case Queen:
		return append(b.bishopMoves(from, piece.Color), b.rookMoves(from, piece.Color)...)
	case King:
		return b.kingMoves(from, piece.Color)
	}
	return nil
}

func (b *Board) pawnMoves(from Position, color Color) []Position {
	var moves []Position
	dir := -1
	startRow := 6
	if color == Black {
		dir = 1
		startRow = 1
	}

	forward := Position{from.Row + dir, from.Col}
	if forward.IsValid() && b.At(forward) == nil {
		moves = append(moves, forward)
		if from.Row == startRow {
			double := Position{from.Row + 2*dir, from.Col}
			if b.At(double) == nil {
				moves = append(moves, double)
			}
		}
	}

	for _, dc := range []int{-1, 1} {
		diag := Position{from.Row + dir, from.Col + dc}
		if diag.IsValid() {
			target := b.At(diag)
			if target != nil && target.Color != color {
				moves = append(moves, diag)
			}
		}
	}
	return moves
}

func (b *Board) knightMoves(from Position, color Color) []Position {
	offsets := [][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}}
	return b.offsetMoves(from, color, offsets)
}

func (b *Board) kingMoves(from Position, color Color) []Position {
	offsets := [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}
	return b.offsetMoves(from, color, offsets)
}

func (b *Board) offsetMoves(from Position, color Color, offsets [][2]int) []Position {
	var moves []Position
	for _, off := range offsets {
		to := Position{from.Row + off[0], from.Col + off[1]}
		if to.IsValid() {
			target := b.At(to)
			if target == nil || target.Color != color {
				moves = append(moves, to)
			}
		}
	}
	return moves
}

func (b *Board) bishopMoves(from Position, color Color) []Position {
	dirs := [][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	return b.slidingMoves(from, color, dirs)
}

func (b *Board) rookMoves(from Position, color Color) []Position {
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	return b.slidingMoves(from, color, dirs)
}

func (b *Board) slidingMoves(from Position, color Color, dirs [][2]int) []Position {
	var moves []Position
	for _, dir := range dirs {
		for i := 1; i < 8; i++ {
			to := Position{from.Row + dir[0]*i, from.Col + dir[1]*i}
			if !to.IsValid() {
				break
			}
			target := b.At(to)
			if target == nil {
				moves = append(moves, to)
			} else {
				if target.Color != color {
					moves = append(moves, to)
				}
				break
			}
		}
	}
	return moves
}

func (b *Board) isLegalMove(from, to Position, color Color) bool {
	originalTo := b.squares[to.Row][to.Col]
	piece := b.squares[from.Row][from.Col]
	b.squares[to.Row][to.Col] = piece
	b.squares[from.Row][from.Col] = nil

	legal := !b.IsCheck(color)

	b.squares[from.Row][from.Col] = piece
	b.squares[to.Row][to.Col] = originalTo
	return legal
}

func (b *Board) findKing(color Color) Position {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.squares[row][col]
			if p != nil && p.Type == King && p.Color == color {
				return Position{row, col}
			}
		}
	}
	return Position{-1, -1}
}

func (b *Board) IsCheck(color Color) bool {
	kingPos := b.findKing(color)
	opponent := color.Opposite()

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.squares[row][col]
			if p != nil && p.Color == opponent {
				for _, move := range b.rawMoves(Position{row, col}, p) {
					if move == kingPos {
						return true
					}
				}
			}
		}
	}
	return false
}

func (b *Board) IsCheckmate(color Color) bool {
	return b.IsCheck(color) && !b.hasLegalMoves(color)
}

func (b *Board) IsStalemate(color Color) bool {
	return !b.IsCheck(color) && !b.hasLegalMoves(color)
}

func (b *Board) hasLegalMoves(color Color) bool {
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.squares[row][col]
			if p != nil && p.Color == color {
				if len(b.ValidMoves(Position{row, col})) > 0 {
					return true
				}
			}
		}
	}
	return false
}
