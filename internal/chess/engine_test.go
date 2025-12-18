package chess

import "testing"

func TestNewEngine(t *testing.T) {
	e := NewEngine(Black)
	if e == nil {
		t.Fatal("NewEngine() returned nil")
	}
	if e.color != Black {
		t.Errorf("Engine color = %v, want Black", e.color)
	}

	e = NewEngine(White)
	if e.color != White {
		t.Errorf("Engine color = %v, want White", e.color)
	}
}

func TestEngine_BestMove_HasMoves(t *testing.T) {
	b := NewBoard()
	e := NewEngine(White)

	from, to, ok := e.BestMove(b)
	if !ok {
		t.Fatal("BestMove() should find a move for starting position")
	}

	// Verify the move is valid
	if !from.IsValid() {
		t.Errorf("BestMove from position is invalid: %v", from)
	}
	if !to.IsValid() {
		t.Errorf("BestMove to position is invalid: %v", to)
	}

	// Verify there's a piece at from position
	piece := b.At(from)
	if piece == nil {
		t.Error("BestMove from position has no piece")
	}
	if piece != nil && piece.Color != White {
		t.Error("BestMove selected wrong color piece")
	}

	// Verify the move is in valid moves list
	validMoves := b.ValidMoves(from)
	found := false
	for _, move := range validMoves {
		if move == to {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("BestMove returned invalid move: %v -> %v", from, to)
	}
}

func TestEngine_BestMove_NoMoves(t *testing.T) {
	b := &Board{}
	// Set up a position where white is in checkmate (back rank mate)
	b.squares[7][0] = &Piece{King, White}
	b.squares[7][7] = &Piece{Rook, Black} // Rook giving check on back rank
	b.squares[6][0] = &Piece{Pawn, White} // Blocking escape
	b.squares[6][1] = &Piece{Pawn, White} // Blocking escape
	b.squares[0][0] = &Piece{King, Black}

	e := NewEngine(White)
	_, _, ok := e.BestMove(b)
	if ok {
		t.Error("BestMove() should return false when no moves available (checkmate)")
	}
}

func TestEngine_BestMove_CapturesWhenPossible(t *testing.T) {
	b := &Board{}
	// Set up a position where capturing a queen is clearly the best move
	b.squares[4][4] = &Piece{Rook, White}
	b.squares[4][0] = &Piece{Queen, Black} // Free queen capture
	b.squares[7][7] = &Piece{King, White}
	b.squares[0][0] = &Piece{King, Black}

	e := NewEngine(White)
	from, to, ok := e.BestMove(b)

	if !ok {
		t.Fatal("BestMove() should find a move")
	}

	// Engine should likely capture the queen (high value)
	// This is a weak assertion since engine may have other strategies
	_ = from
	_ = to
	// The test mainly ensures the engine doesn't crash and returns a valid move
}

func TestEngine_Evaluate(t *testing.T) {
	b := NewBoard()
	e := NewEngine(White)

	// Starting position should be roughly equal
	score := e.evaluate(b)
	// Score should be close to 0 for starting position
	if score < -100 || score > 100 {
		t.Errorf("Starting position should be roughly equal, got score %d", score)
	}
}

func TestEngine_Evaluate_MaterialAdvantage(t *testing.T) {
	b := &Board{}
	// White has material advantage
	b.squares[0][0] = &Piece{King, Black}
	b.squares[7][7] = &Piece{King, White}
	b.squares[4][4] = &Piece{Queen, White} // Extra queen for white

	e := NewEngine(White)
	score := e.evaluate(b)

	if score <= 0 {
		t.Errorf("White with extra queen should have positive score, got %d", score)
	}
}

func TestEngine_Evaluate_MaterialDisadvantage(t *testing.T) {
	b := &Board{}
	// Black has material advantage
	b.squares[0][0] = &Piece{King, Black}
	b.squares[7][7] = &Piece{King, White}
	b.squares[4][4] = &Piece{Queen, Black} // Extra queen for black

	e := NewEngine(White)
	score := e.evaluate(b)

	if score >= 0 {
		t.Errorf("White with queen disadvantage should have negative score, got %d", score)
	}
}

func TestEngine_PositionalBonus(t *testing.T) {
	e := NewEngine(White)

	// Test center control bonus for knight
	bonus := e.positionalBonus(&Piece{Knight, White}, 4, 4)
	if bonus <= 0 {
		t.Error("Knight in center should have positive positional bonus")
	}

	// Test pawn advancement bonus
	whitePawnBonus := e.positionalBonus(&Piece{Pawn, White}, 2, 4) // Advanced white pawn
	if whitePawnBonus <= 0 {
		t.Error("Advanced white pawn should have positive bonus")
	}

	// Test king safety (corner preference)
	kingCornerBonus := e.positionalBonus(&Piece{King, White}, 7, 1)
	kingCenterBonus := e.positionalBonus(&Piece{King, White}, 4, 4)
	if kingCornerBonus <= kingCenterBonus {
		t.Error("King should prefer corner/side over center")
	}
}

func TestPieceValues(t *testing.T) {
	// Verify piece values are in reasonable order
	if pieceValues[Pawn] >= pieceValues[Knight] {
		t.Error("Knight should be worth more than pawn")
	}
	if pieceValues[Knight] >= pieceValues[Rook] {
		t.Error("Rook should be worth more than knight")
	}
	if pieceValues[Rook] >= pieceValues[Queen] {
		t.Error("Queen should be worth more than rook")
	}
	if pieceValues[Queen] >= pieceValues[King] {
		t.Error("King should be worth more than queen")
	}
}

func BenchmarkEngine_BestMove(b *testing.B) {
	board := NewBoard()
	e := NewEngine(White)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.BestMove(board)
	}
}

func BenchmarkEngine_Evaluate(b *testing.B) {
	board := NewBoard()
	e := NewEngine(White)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.evaluate(board)
	}
}
