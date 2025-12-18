package game

import (
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish/bubbletea"

	"chesssh/internal/chess"
	"chesssh/internal/ui"
)

type sessionState int

const (
	stateMenu sessionState = iota
	statePlaying
	stateGameOver
)

type gameMode int

const (
	modeHuman gameMode = iota
	modeComputer
)

type computerMoveMsg struct {
	from, to chess.Position
}

type Model struct {
	board       *chess.Board
	engine      *chess.Engine
	cursor      chess.Position
	selected    *chess.Position
	validMoves  []chess.Position
	state       sessionState
	mode        gameMode
	turn        chess.Color
	playerColor chess.Color
	status      string
	thinking    bool
	help        help.Model
	keys        keyMap
	width       int
	height      int
	playerName  string
}

type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Left   key.Binding
	Right  key.Binding
	Select key.Binding
	Cancel key.Binding
	New    key.Binding
	Mode   key.Binding
	Quit   key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up:     key.NewBinding(key.WithKeys("up", "k", "w"), key.WithHelp("↑/k", "up")),
		Down:   key.NewBinding(key.WithKeys("down", "j", "s"), key.WithHelp("↓/j", "down")),
		Left:   key.NewBinding(key.WithKeys("left", "h", "a"), key.WithHelp("←/h", "left")),
		Right:  key.NewBinding(key.WithKeys("right", "l", "d"), key.WithHelp("→/l", "right")),
		Select: key.NewBinding(key.WithKeys("enter", " "), key.WithHelp("enter", "select")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		New:    key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new game")),
		Mode:   key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "toggle mode")),
		Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Left, k.Right, k.Select, k.Mode, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Up, k.Down, k.Left, k.Right}, {k.Select, k.Cancel, k.New, k.Mode, k.Quit}}
}

func NewProgram(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := sess.Pty()
	m := NewModel(sess.User(), pty.Window.Width, pty.Window.Height)
	return m, bubbletea.MakeOptions(sess)
}

func NewModel(playerName string, width, height int) Model {
	return Model{
		board:       chess.NewBoard(),
		engine:      chess.NewEngine(chess.Black),
		cursor:      chess.Position{Row: 6, Col: 4},
		state:       statePlaying,
		mode:        modeComputer,
		turn:        chess.White,
		playerColor: chess.White,
		status:      "Your turn (White)",
		help:        help.New(),
		keys:        defaultKeyMap(),
		width:       width,
		height:      height,
		playerName:  playerName,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case computerMoveMsg:
		m.thinking = false
		m.board.Move(msg.from, msg.to)
		m.turn = m.turn.Opposite()
		m.status = "Your turn (" + m.playerColor.String() + ")"
		if m.board.IsCheckmate(m.turn) {
			m.state = stateGameOver
			m.status = "Computer wins by checkmate!"
		} else if m.board.IsCheck(m.turn) {
			m.status = "Check! Your turn"
		} else if m.board.IsStalemate(m.turn) {
			m.state = stateGameOver
			m.status = "Stalemate! It's a draw."
		}
		return m, nil

	case tea.KeyMsg:
		if m.thinking {
			if key.Matches(msg, m.keys.Quit) {
				return m, tea.Quit
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Mode):
			if m.mode == modeHuman {
				m.mode = modeComputer
				m.status = "Mode: vs Computer"
			} else {
				m.mode = modeHuman
				m.status = "Mode: vs Human"
			}
			m = m.resetGame()
			return m, nil

		case key.Matches(msg, m.keys.New):
			m = m.resetGame()
			return m, nil

		case key.Matches(msg, m.keys.Up):
			if m.cursor.Row > 0 {
				m.cursor.Row--
			}
		case key.Matches(msg, m.keys.Down):
			if m.cursor.Row < 7 {
				m.cursor.Row++
			}
		case key.Matches(msg, m.keys.Left):
			if m.cursor.Col > 0 {
				m.cursor.Col--
			}
		case key.Matches(msg, m.keys.Right):
			if m.cursor.Col < 7 {
				m.cursor.Col++
			}

		case key.Matches(msg, m.keys.Cancel):
			m.selected = nil
			m.validMoves = nil

		case key.Matches(msg, m.keys.Select):
			if m.state != statePlaying {
				return m, nil
			}
			if m.mode == modeComputer && m.turn != m.playerColor {
				return m, nil
			}
			return m.handleSelect()
		}
	}
	return m, nil
}

func (m Model) resetGame() Model {
	m.board = chess.NewBoard()
	m.turn = chess.White
	m.selected = nil
	m.validMoves = nil
	m.state = statePlaying
	m.thinking = false
	if m.mode == modeComputer {
		m.engine = chess.NewEngine(chess.Black)
		m.playerColor = chess.White
		m.status = "Your turn (White)"
	} else {
		m.status = "White's turn"
	}
	return m
}

func (m Model) handleSelect() (Model, tea.Cmd) {
	if m.selected == nil {
		piece := m.board.At(m.cursor)
		if piece != nil && piece.Color == m.turn {
			m.selected = &chess.Position{Row: m.cursor.Row, Col: m.cursor.Col}
			m.validMoves = m.board.ValidMoves(*m.selected)
		}
		return m, nil
	}

	if m.isValidMove(m.cursor) {
		m.board.Move(*m.selected, m.cursor)
		m.turn = m.turn.Opposite()

		if m.board.IsCheckmate(m.turn) {
			m.state = stateGameOver
			m.status = m.turn.Opposite().String() + " wins by checkmate!"
			m.selected = nil
			m.validMoves = nil
			return m, nil
		} else if m.board.IsCheck(m.turn) {
			m.status = m.turn.String() + " is in check!"
		} else if m.board.IsStalemate(m.turn) {
			m.state = stateGameOver
			m.status = "Stalemate! It's a draw."
			m.selected = nil
			m.validMoves = nil
			return m, nil
		} else if m.mode == modeComputer {
			m.status = "Computer thinking..."
			m.thinking = true
			m.selected = nil
			m.validMoves = nil
			return m, m.computerMove()
		} else {
			m.status = m.turn.String() + "'s turn"
		}
	}
	m.selected = nil
	m.validMoves = nil
	return m, nil
}

func (m Model) computerMove() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(300 * time.Millisecond)
		from, to, ok := m.engine.BestMove(m.board)
		if !ok {
			return nil
		}
		return computerMoveMsg{from: from, to: to}
	}
}

func (m Model) isValidMove(pos chess.Position) bool {
	for _, move := range m.validMoves {
		if move == pos {
			return true
		}
	}
	return false
}

func (m Model) View() string {
	title := ui.TitleStyle.Render("♔ SSH Chess ♚")
	welcome := ui.SubtitleStyle.Render("Welcome, " + m.playerName)

	modeStr := "vs Human"
	if m.mode == modeComputer {
		modeStr = "vs Computer"
	}
	modeView := ui.SubtitleStyle.Render("Mode: " + modeStr)

	boardView := ui.RenderBoard(m.board, m.cursor, m.selected, m.validMoves)
	statusView := ui.StatusStyle.Render(m.status)
	helpView := m.help.View(m.keys)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		welcome,
		modeView,
		"",
		boardView,
		"",
		statusView,
		"",
		helpView,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}
