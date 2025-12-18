package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"chesssh/internal/chess"
)

const (
	squareWidth  = 7
	squareHeight = 3
)

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Padding(0, 2)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)

	StatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true)

	// Piece color styles
	whitePieceStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	blackPieceStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("0"))

	lightSquare = lipgloss.NewStyle().
			Background(lipgloss.Color("223")).
			Width(squareWidth).
			Height(squareHeight).
			Align(lipgloss.Center, lipgloss.Center)

	darkSquare = lipgloss.NewStyle().
			Background(lipgloss.Color("95")).
			Width(squareWidth).
			Height(squareHeight).
			Align(lipgloss.Center, lipgloss.Center)

	cursorStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("208")).
			Width(squareWidth).
			Height(squareHeight).
			Align(lipgloss.Center, lipgloss.Center)

	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("226")).
			Width(squareWidth).
			Height(squareHeight).
			Align(lipgloss.Center, lipgloss.Center)

	validMoveStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("72")).
			Width(squareWidth).
			Height(squareHeight).
			Align(lipgloss.Center, lipgloss.Center)

	// Blue highlight when cursor is on a valid move
	cursorOnValidStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("33")).
				Width(squareWidth).
				Height(squareHeight).
				Align(lipgloss.Center, lipgloss.Center)

	boardBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))

	fileLabels = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Width(squareWidth).
			Align(lipgloss.Center)

	rankLabels = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Width(3).
			Align(lipgloss.Center)
)

func RenderBoard(board *chess.Board, cursor chess.Position, selected *chess.Position, validMoves []chess.Position) string {
	validMap := make(map[chess.Position]bool)
	for _, m := range validMoves {
		validMap[m] = true
	}

	var rows []string
	rows = append(rows, renderFileLabels())

	for row := 0; row < 8; row++ {
		var cells []string
		cells = append(cells, rankLabels.Render(string('8'-rune(row))))

		for col := 0; col < 8; col++ {
			pos := chess.Position{Row: row, Col: col}
			piece := board.At(pos)
			content := " "

			// Determine base style for the square
			style := squareStyle(row, col)
			if selected != nil && *selected == pos {
				style = selectedStyle
			} else if cursor == pos && validMap[pos] {
				style = cursorOnValidStyle
			} else if cursor == pos {
				style = cursorStyle
			} else if validMap[pos] {
				style = validMoveStyle
			}

			// Apply piece with its own foreground color
			if piece != nil {
				content = piece.Symbol()
				// Set foreground color based on piece color
				if piece.Color == chess.Black {
					style = style.Foreground(lipgloss.Color("0"))
				} else {
					style = style.Foreground(lipgloss.Color("255"))
				}
			}

			cells = append(cells, style.Render(content))
		}
		cells = append(cells, rankLabels.Render(string('8'-rune(row))))
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Center, cells...))
	}

	rows = append(rows, renderFileLabels())
	return boardBorder.Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func renderFileLabels() string {
	var labels []string
	labels = append(labels, rankLabels.Render(" "))
	for _, f := range "abcdefgh" {
		labels = append(labels, fileLabels.Render(string(f)))
	}
	labels = append(labels, rankLabels.Render(" "))
	return lipgloss.JoinHorizontal(lipgloss.Center, labels...)
}

func squareStyle(row, col int) lipgloss.Style {
	if (row+col)%2 == 0 {
		return lightSquare
	}
	return darkSquare
}

func RenderPieces(color chess.Color) string {
	pieces := []chess.PieceType{chess.King, chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn}
	var symbols []string
	for _, pt := range pieces {
		p := chess.Piece{Type: pt, Color: color}
		symbols = append(symbols, p.Symbol())
	}
	return strings.Join(symbols, " ")
}
