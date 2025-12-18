package chess

import "testing"

func TestNewBoard(t *testing.T) {
	b := NewBoard()

	// Test that board is created
	if b == nil {
		t.Fatal("NewBoard() returned nil")
	}

	// Test initial piece positions
	tests := []struct {
		pos      Position
		expected *Piece
	}{
		// Black back row
		{Position{0, 0}, &Piece{Rook, Black}},
		{Position{0, 1}, &Piece{Knight, Black}},
		{Position{0, 2}, &Piece{Bishop, Black}},
		{Position{0, 3}, &Piece{Queen, Black}},
		{Position{0, 4}, &Piece{King, Black}},
		{Position{0, 5}, &Piece{Bishop, Black}},
		{Position{0, 6}, &Piece{Knight, Black}},
		{Position{0, 7}, &Piece{Rook, Black}},
		// Black pawns
		{Position{1, 0}, &Piece{Pawn, Black}},
		{Position{1, 4}, &Piece{Pawn, Black}},
		{Position{1, 7}, &Piece{Pawn, Black}},
		// Empty middle
		{Position{3, 4}, nil},
		{Position{4, 4}, nil},
		// White pawns
		{Position{6, 0}, &Piece{Pawn, White}},
		{Position{6, 4}, &Piece{Pawn, White}},
		{Position{6, 7}, &Piece{Pawn, White}},
		// White back row
		{Position{7, 0}, &Piece{Rook, White}},
		{Position{7, 1}, &Piece{Knight, White}},
		{Position{7, 2}, &Piece{Bishop, White}},
		{Position{7, 3}, &Piece{Queen, White}},
		{Position{7, 4}, &Piece{King, White}},
		{Position{7, 5}, &Piece{Bishop, White}},
		{Position{7, 6}, &Piece{Knight, White}},
		{Position{7, 7}, &Piece{Rook, White}},
	}

	for _, tt := range tests {
		piece := b.At(tt.pos)
		if tt.expected == nil {
			if piece != nil {
				t.Errorf("At(%v) = %v, want nil", tt.pos, piece)
			}
		} else {
			if piece == nil {
				t.Errorf("At(%v) = nil, want %v", tt.pos, tt.expected)
			} else if piece.Type != tt.expected.Type || piece.Color != tt.expected.Color {
				t.Errorf("At(%v) = %v, want %v", tt.pos, piece, tt.expected)
			}
		}
	}
}

func TestBoard_At_InvalidPosition(t *testing.T) {
	b := NewBoard()

	invalidPositions := []Position{
		{-1, 0},
		{0, -1},
		{8, 0},
		{0, 8},
	}

	for _, pos := range invalidPositions {
		if piece := b.At(pos); piece != nil {
			t.Errorf("At(%v) = %v, want nil for invalid position", pos, piece)
		}
	}
}

func TestBoard_Move(t *testing.T) {
	b := NewBoard()

	// Move white pawn e2-e4
	from := Position{6, 4}
	to := Position{4, 4}

	piece := b.At(from)
	if piece == nil || piece.Type != Pawn || piece.Color != White {
		t.Fatalf("Expected white pawn at %v", from)
	}

	b.Move(from, to)

	// Check piece moved
	if b.At(from) != nil {
		t.Errorf("Source square should be empty after move")
	}
	movedPiece := b.At(to)
	if movedPiece == nil {
		t.Fatal("Destination square should have piece after move")
	}
	if movedPiece.Type != Pawn || movedPiece.Color != White {
		t.Errorf("Moved piece should be white pawn, got %v", movedPiece)
	}
}

func TestBoard_Move_PawnPromotion(t *testing.T) {
	b := &Board{}
	// Set up a white pawn about to promote
	b.squares[1][0] = &Piece{Pawn, White}
	b.squares[7][4] = &Piece{King, White}
	b.squares[0][4] = &Piece{King, Black}

	b.Move(Position{1, 0}, Position{0, 0})

	promotedPiece := b.At(Position{0, 0})
	if promotedPiece == nil {
		t.Fatal("Expected piece after promotion")
	}
	if promotedPiece.Type != Queen {
		t.Errorf("Pawn should promote to Queen, got %v", promotedPiece.Type)
	}
	if promotedPiece.Color != White {
		t.Errorf("Promoted piece should be White")
	}
}

func TestBoard_Move_BlackPawnPromotion(t *testing.T) {
	b := &Board{}
	// Set up a black pawn about to promote
	b.squares[6][0] = &Piece{Pawn, Black}
	b.squares[7][4] = &Piece{King, White}
	b.squares[0][4] = &Piece{King, Black}

	b.Move(Position{6, 0}, Position{7, 0})

	promotedPiece := b.At(Position{7, 0})
	if promotedPiece == nil {
		t.Fatal("Expected piece after promotion")
	}
	if promotedPiece.Type != Queen {
		t.Errorf("Pawn should promote to Queen, got %v", promotedPiece.Type)
	}
	if promotedPiece.Color != Black {
		t.Errorf("Promoted piece should be Black")
	}
}

func TestBoard_ValidMoves_Pawn(t *testing.T) {
	b := NewBoard()

	// White pawn at starting position should have 2 moves
	moves := b.ValidMoves(Position{6, 4})
	if len(moves) != 2 {
		t.Errorf("Starting pawn should have 2 valid moves, got %d", len(moves))
	}

	// Check the expected moves
	expectedMoves := map[Position]bool{
		{5, 4}: true, // single advance
		{4, 4}: true, // double advance
	}
	for _, move := range moves {
		if !expectedMoves[move] {
			t.Errorf("Unexpected move: %v", move)
		}
	}
}

func TestBoard_ValidMoves_Knight(t *testing.T) {
	b := NewBoard()

	// White knight at b1 should have 2 moves (blocked by own pieces)
	moves := b.ValidMoves(Position{7, 1})
	if len(moves) != 2 {
		t.Errorf("Starting knight should have 2 valid moves, got %d", len(moves))
	}

	expectedMoves := map[Position]bool{
		{5, 0}: true, // Na3
		{5, 2}: true, // Nc3
	}
	for _, move := range moves {
		if !expectedMoves[move] {
			t.Errorf("Unexpected knight move: %v", move)
		}
	}
}

func TestBoard_ValidMoves_EmptySquare(t *testing.T) {
	b := NewBoard()

	moves := b.ValidMoves(Position{4, 4})
	if moves != nil {
		t.Errorf("Empty square should return nil moves, got %v", moves)
	}
}

func TestBoard_IsCheck(t *testing.T) {
	b := &Board{}
	// Set up a simple check scenario
	b.squares[0][4] = &Piece{King, Black}
	b.squares[7][4] = &Piece{King, White}
	b.squares[4][4] = &Piece{Rook, White} // Rook attacking black king

	if !b.IsCheck(Black) {
		t.Error("Black should be in check")
	}
	if b.IsCheck(White) {
		t.Error("White should not be in check")
	}
}

func TestBoard_IsCheckmate(t *testing.T) {
	b := &Board{}
	// Set up back rank mate: king trapped on back rank
	b.squares[0][0] = &Piece{King, Black}
	b.squares[0][7] = &Piece{Rook, White} // Rook giving check on back rank
	b.squares[1][0] = &Piece{Pawn, Black} // Blocking escape
	b.squares[1][1] = &Piece{Pawn, Black} // Blocking escape
	b.squares[7][4] = &Piece{King, White}

	// This creates a back rank checkmate
	if !b.IsCheckmate(Black) {
		t.Error("Black should be in checkmate")
	}
}

func TestBoard_IsStalemate(t *testing.T) {
	b := &Board{}
	// Set up stalemate: black king in corner, white queen blocking
	b.squares[0][0] = &Piece{King, Black}
	b.squares[1][2] = &Piece{Queen, White}
	b.squares[2][1] = &Piece{King, White}

	if !b.IsStalemate(Black) {
		t.Error("Black should be in stalemate")
	}
	if b.IsCheckmate(Black) {
		t.Error("Black should not be in checkmate (stalemate, not check)")
	}
}

func TestBoard_IsCheck_NotInCheck(t *testing.T) {
	b := NewBoard()

	if b.IsCheck(White) {
		t.Error("White should not be in check at start")
	}
	if b.IsCheck(Black) {
		t.Error("Black should not be in check at start")
	}
}

func TestBoard_ValidMoves_BlocksCheck(t *testing.T) {
	b := &Board{}
	// Set up a scenario where only blocking moves are valid
	b.squares[0][4] = &Piece{King, Black}
	b.squares[0][0] = &Piece{Rook, Black}
	b.squares[4][4] = &Piece{Rook, White} // Attacking king
	b.squares[7][4] = &Piece{King, White}

	// The black rook should be able to block at row 0, col 4 is blocked by king
	// Actually, rook at 0,0 can move to 0,4 but that's where the king is
	// Let's check that the king must move or block
	kingMoves := b.ValidMoves(Position{0, 4})

	// King should only be able to move to squares not attacked
	for _, move := range kingMoves {
		// Simulate the move and check it doesn't leave king in check
		b.squares[move.Row][move.Col] = b.squares[0][4]
		b.squares[0][4] = nil
		if b.IsCheck(Black) {
			t.Errorf("King move to %v should be illegal (still in check)", move)
		}
		b.squares[0][4] = b.squares[move.Row][move.Col]
		b.squares[move.Row][move.Col] = nil
	}
}

func TestBoard_SlidingPieces(t *testing.T) {
	b := &Board{}
	// Test rook movement in open position
	b.squares[4][4] = &Piece{Rook, White}
	b.squares[7][4] = &Piece{King, White}
	b.squares[0][0] = &Piece{King, Black}

	moves := b.ValidMoves(Position{4, 4})

	// Rook should be able to move in all 4 directions
	// Up: 4 squares (0,1,2,3), Down: 2 squares (5,6, blocked at 7 by king)
	// Left: 4 squares (0,1,2,3), Right: 3 squares (5,6,7)
	// Total: 4 + 2 + 4 + 3 = 13
	if len(moves) < 10 {
		t.Errorf("Rook should have many moves in open position, got %d", len(moves))
	}
}

func TestBoard_BishopMoves(t *testing.T) {
	b := &Board{}
	b.squares[4][4] = &Piece{Bishop, White}
	b.squares[7][7] = &Piece{King, White}
	b.squares[0][0] = &Piece{King, Black}

	moves := b.ValidMoves(Position{4, 4})

	// Bishop in center should have diagonal moves
	if len(moves) < 8 {
		t.Errorf("Bishop in center should have many diagonal moves, got %d", len(moves))
	}
}

func TestBoard_QueenMoves(t *testing.T) {
	b := &Board{}
	b.squares[4][4] = &Piece{Queen, White}
	b.squares[7][7] = &Piece{King, White}
	b.squares[0][0] = &Piece{King, Black}

	moves := b.ValidMoves(Position{4, 4})

	// Queen combines rook and bishop moves
	// Should have more moves than either alone
	if len(moves) < 20 {
		t.Errorf("Queen in center should have many moves, got %d", len(moves))
	}
}

func TestBoard_KingMoves(t *testing.T) {
	b := &Board{}
	b.squares[4][4] = &Piece{King, White}
	b.squares[0][0] = &Piece{King, Black}

	moves := b.ValidMoves(Position{4, 4})

	// King in center should have 8 moves (all adjacent squares)
	if len(moves) != 8 {
		t.Errorf("King in center should have 8 moves, got %d", len(moves))
	}
}

func TestBoard_PawnCapture(t *testing.T) {
	b := &Board{}
	b.squares[4][4] = &Piece{Pawn, White}
	b.squares[3][3] = &Piece{Pawn, Black} // Capturable
	b.squares[3][5] = &Piece{Pawn, Black} // Capturable
	b.squares[7][4] = &Piece{King, White}
	b.squares[0][4] = &Piece{King, Black}

	moves := b.ValidMoves(Position{4, 4})

	// Pawn should be able to: advance 1, capture left, capture right
	expectedMoves := map[Position]bool{
		{3, 4}: true, // advance
		{3, 3}: true, // capture left
		{3, 5}: true, // capture right
	}

	if len(moves) != 3 {
		t.Errorf("Pawn with captures should have 3 moves, got %d: %v", len(moves), moves)
	}

	for _, move := range moves {
		if !expectedMoves[move] {
			t.Errorf("Unexpected pawn move: %v", move)
		}
	}
}
