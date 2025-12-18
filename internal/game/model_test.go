package game

import (
	"testing"

	"chesssh/internal/chess"
)

func TestNewModel(t *testing.T) {
	m := NewModel("testuser", 80, 24)

	if m.playerName != "testuser" {
		t.Errorf("playerName = %v, want testuser", m.playerName)
	}
	if m.width != 80 {
		t.Errorf("width = %v, want 80", m.width)
	}
	if m.height != 24 {
		t.Errorf("height = %v, want 24", m.height)
	}
	if m.board == nil {
		t.Error("board should not be nil")
	}
	if m.engine == nil {
		t.Error("engine should not be nil")
	}
	if m.turn != chess.White {
		t.Errorf("turn = %v, want White", m.turn)
	}
	if m.playerColor != chess.White {
		t.Errorf("playerColor = %v, want White", m.playerColor)
	}
	if m.state != statePlaying {
		t.Errorf("state = %v, want statePlaying", m.state)
	}
	if m.mode != modeComputer {
		t.Errorf("mode = %v, want modeComputer", m.mode)
	}
}

func TestModel_Init(t *testing.T) {
	m := NewModel("testuser", 80, 24)
	cmd := m.Init()

	if cmd != nil {
		t.Error("Init() should return nil")
	}
}

func TestModel_View(t *testing.T) {
	m := NewModel("testuser", 80, 24)
	view := m.View()

	if view == "" {
		t.Error("View() should not return empty string")
	}

	// Check that view contains expected elements
	if !contains(view, "SSH Chess") {
		t.Error("View should contain title")
	}
	if !contains(view, "testuser") {
		t.Error("View should contain player name")
	}
}

func TestModel_isValidMove(t *testing.T) {
	m := NewModel("testuser", 80, 24)

	// No moves are valid when nothing is selected
	if m.isValidMove(chess.Position{Row: 4, Col: 4}) {
		t.Error("No moves should be valid when validMoves is empty")
	}

	// Set up valid moves
	m.validMoves = []chess.Position{
		{Row: 5, Col: 4},
		{Row: 4, Col: 4},
	}

	if !m.isValidMove(chess.Position{Row: 5, Col: 4}) {
		t.Error("Move should be valid when in validMoves")
	}
	if !m.isValidMove(chess.Position{Row: 4, Col: 4}) {
		t.Error("Move should be valid when in validMoves")
	}
	if m.isValidMove(chess.Position{Row: 3, Col: 4}) {
		t.Error("Move should be invalid when not in validMoves")
	}
}

func TestModel_resetGame(t *testing.T) {
	m := NewModel("testuser", 80, 24)

	// Modify state
	m.turn = chess.Black
	m.selected = &chess.Position{Row: 4, Col: 4}
	m.validMoves = []chess.Position{{Row: 3, Col: 4}}
	m.state = stateGameOver
	m.thinking = true

	// Reset
	m = m.resetGame()

	if m.turn != chess.White {
		t.Errorf("turn should be White after reset, got %v", m.turn)
	}
	if m.selected != nil {
		t.Error("selected should be nil after reset")
	}
	if m.validMoves != nil {
		t.Error("validMoves should be nil after reset")
	}
	if m.state != statePlaying {
		t.Errorf("state should be statePlaying after reset, got %v", m.state)
	}
	if m.thinking {
		t.Error("thinking should be false after reset")
	}
}

func TestModel_resetGame_HumanMode(t *testing.T) {
	m := NewModel("testuser", 80, 24)
	m.mode = modeHuman

	m = m.resetGame()

	if m.status != "White's turn" {
		t.Errorf("status should be \"White's turn\" in human mode, got %q", m.status)
	}
}

func TestModel_resetGame_ComputerMode(t *testing.T) {
	m := NewModel("testuser", 80, 24)
	m.mode = modeComputer

	m = m.resetGame()

	if m.status != "Your turn (White)" {
		t.Errorf("status should be \"Your turn (White)\" in computer mode, got %q", m.status)
	}
	if m.playerColor != chess.White {
		t.Errorf("playerColor should be White, got %v", m.playerColor)
	}
}

func TestKeyMap_ShortHelp(t *testing.T) {
	keys := defaultKeyMap()
	help := keys.ShortHelp()

	if len(help) == 0 {
		t.Error("ShortHelp should return key bindings")
	}
}

func TestKeyMap_FullHelp(t *testing.T) {
	keys := defaultKeyMap()
	help := keys.FullHelp()

	if len(help) == 0 {
		t.Error("FullHelp should return key binding groups")
	}
	for _, group := range help {
		if len(group) == 0 {
			t.Error("Each help group should have key bindings")
		}
	}
}

func TestDefaultKeyMap(t *testing.T) {
	keys := defaultKeyMap()

	// Verify all key bindings are set
	if keys.Up.Keys() == nil {
		t.Error("Up key should be bound")
	}
	if keys.Down.Keys() == nil {
		t.Error("Down key should be bound")
	}
	if keys.Left.Keys() == nil {
		t.Error("Left key should be bound")
	}
	if keys.Right.Keys() == nil {
		t.Error("Right key should be bound")
	}
	if keys.Select.Keys() == nil {
		t.Error("Select key should be bound")
	}
	if keys.Cancel.Keys() == nil {
		t.Error("Cancel key should be bound")
	}
	if keys.New.Keys() == nil {
		t.Error("New key should be bound")
	}
	if keys.Mode.Keys() == nil {
		t.Error("Mode key should be bound")
	}
	if keys.Quit.Keys() == nil {
		t.Error("Quit key should be bound")
	}
}

func TestSessionState(t *testing.T) {
	// Verify session states are distinct
	if stateMenu == statePlaying {
		t.Error("stateMenu and statePlaying should be different")
	}
	if statePlaying == stateGameOver {
		t.Error("statePlaying and stateGameOver should be different")
	}
	if stateMenu == stateGameOver {
		t.Error("stateMenu and stateGameOver should be different")
	}
}

func TestGameMode(t *testing.T) {
	// Verify game modes are distinct
	if modeHuman == modeComputer {
		t.Error("modeHuman and modeComputer should be different")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
