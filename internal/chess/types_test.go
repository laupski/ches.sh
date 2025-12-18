package chess

import "testing"

func TestColor_String(t *testing.T) {
	tests := []struct {
		color    Color
		expected string
	}{
		{White, "White"},
		{Black, "Black"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.color.String(); got != tt.expected {
				t.Errorf("Color.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestColor_Opposite(t *testing.T) {
	tests := []struct {
		color    Color
		expected Color
	}{
		{White, Black},
		{Black, White},
	}

	for _, tt := range tests {
		t.Run(tt.color.String(), func(t *testing.T) {
			if got := tt.color.Opposite(); got != tt.expected {
				t.Errorf("Color.Opposite() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPiece_Symbol(t *testing.T) {
	tests := []struct {
		name     string
		piece    Piece
		expected string
	}{
		{"White Pawn", Piece{Pawn, White}, "♙"},
		{"White Knight", Piece{Knight, White}, "♘"},
		{"White Bishop", Piece{Bishop, White}, "♗"},
		{"White Rook", Piece{Rook, White}, "♖"},
		{"White Queen", Piece{Queen, White}, "♕"},
		{"White King", Piece{King, White}, "♔"},
		{"Black Pawn", Piece{Pawn, Black}, "♟"},
		{"Black Knight", Piece{Knight, Black}, "♞"},
		{"Black Bishop", Piece{Bishop, Black}, "♝"},
		{"Black Rook", Piece{Rook, Black}, "♜"},
		{"Black Queen", Piece{Queen, Black}, "♛"},
		{"Black King", Piece{King, Black}, "♚"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.piece.Symbol(); got != tt.expected {
				t.Errorf("Piece.Symbol() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPosition_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		pos      Position
		expected bool
	}{
		{"Valid center", Position{4, 4}, true},
		{"Valid corner 0,0", Position{0, 0}, true},
		{"Valid corner 7,7", Position{7, 7}, true},
		{"Valid edge", Position{0, 4}, true},
		{"Invalid negative row", Position{-1, 4}, false},
		{"Invalid negative col", Position{4, -1}, false},
		{"Invalid row too high", Position{8, 4}, false},
		{"Invalid col too high", Position{4, 8}, false},
		{"Invalid both negative", Position{-1, -1}, false},
		{"Invalid both too high", Position{8, 8}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pos.IsValid(); got != tt.expected {
				t.Errorf("Position.IsValid() = %v, want %v", got, tt.expected)
			}
		})
	}
}
