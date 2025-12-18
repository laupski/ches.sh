package chess

const (
	maxDepth = 3
	infinity = 1000000
)

var pieceValues = map[PieceType]int{
	Pawn:   100,
	Knight: 320,
	Bishop: 330,
	Rook:   500,
	Queen:  900,
	King:   20000,
}

type Engine struct {
	color Color
}

func NewEngine(color Color) *Engine {
	return &Engine{color: color}
}

func (e *Engine) BestMove(b *Board) (from, to Position, ok bool) {
	bestScore := -infinity
	var bestFrom, bestTo Position
	found := false

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.At(Position{row, col})
			if p == nil || p.Color != e.color {
				continue
			}
			from := Position{row, col}
			for _, move := range b.ValidMoves(from) {
				score := e.evaluateMove(b, from, move)
				if score > bestScore {
					bestScore = score
					bestFrom = from
					bestTo = move
					found = true
				}
			}
		}
	}
	return bestFrom, bestTo, found
}

func (e *Engine) evaluateMove(b *Board, from, to Position) int {
	captured := b.squares[to.Row][to.Col]
	piece := b.squares[from.Row][from.Col]
	b.squares[to.Row][to.Col] = piece
	b.squares[from.Row][from.Col] = nil

	score := e.minimax(b, maxDepth-1, -infinity, infinity, false)

	b.squares[from.Row][from.Col] = piece
	b.squares[to.Row][to.Col] = captured
	return score
}

func (e *Engine) minimax(b *Board, depth int, alpha, beta int, maximizing bool) int {
	if depth == 0 {
		return e.evaluate(b)
	}

	color := e.color
	if !maximizing {
		color = e.color.Opposite()
	}

	if b.IsCheckmate(color) {
		if maximizing {
			return -infinity + (maxDepth - depth)
		}
		return infinity - (maxDepth - depth)
	}

	if maximizing {
		maxEval := -infinity
		for row := 0; row < 8; row++ {
			for col := 0; col < 8; col++ {
				p := b.At(Position{row, col})
				if p == nil || p.Color != color {
					continue
				}
				from := Position{row, col}
				for _, to := range b.ValidMoves(from) {
					captured := b.squares[to.Row][to.Col]
					piece := b.squares[from.Row][from.Col]
					b.squares[to.Row][to.Col] = piece
					b.squares[from.Row][from.Col] = nil

					eval := e.minimax(b, depth-1, alpha, beta, false)

					b.squares[from.Row][from.Col] = piece
					b.squares[to.Row][to.Col] = captured

					if eval > maxEval {
						maxEval = eval
					}
					if eval > alpha {
						alpha = eval
					}
					if beta <= alpha {
						return maxEval
					}
				}
			}
		}
		return maxEval
	}

	minEval := infinity
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.At(Position{row, col})
			if p == nil || p.Color != color {
				continue
			}
			from := Position{row, col}
			for _, to := range b.ValidMoves(from) {
				captured := b.squares[to.Row][to.Col]
				piece := b.squares[from.Row][from.Col]
				b.squares[to.Row][to.Col] = piece
				b.squares[from.Row][from.Col] = nil

				eval := e.minimax(b, depth-1, alpha, beta, true)

				b.squares[from.Row][from.Col] = piece
				b.squares[to.Row][to.Col] = captured

				if eval < minEval {
					minEval = eval
				}
				if eval < beta {
					beta = eval
				}
				if beta <= alpha {
					return minEval
				}
			}
		}
	}
	return minEval
}

func (e *Engine) evaluate(b *Board) int {
	score := 0
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			p := b.At(Position{row, col})
			if p == nil {
				continue
			}
			value := pieceValues[p.Type]
			value += e.positionalBonus(p, row, col)
			if p.Color == e.color {
				score += value
			} else {
				score -= value
			}
		}
	}
	return score
}

func (e *Engine) positionalBonus(p *Piece, row, col int) int {
	center := 0
	if col >= 2 && col <= 5 && row >= 2 && row <= 5 {
		center = 10
	}
	if col >= 3 && col <= 4 && row >= 3 && row <= 4 {
		center = 20
	}

	switch p.Type {
	case Pawn:
		if p.Color == White {
			return (6 - row) * 10 // advance pawns
		}
		return (row - 1) * 10
	case Knight, Bishop:
		return center
	case Rook:
		if p.Color == White && row == 1 {
			return 15 // 7th rank
		}
		if p.Color == Black && row == 6 {
			return 15
		}
	case King:
		// prefer castled position early
		if col <= 2 || col >= 5 {
			return 20
		}
	}
	return 0
}
