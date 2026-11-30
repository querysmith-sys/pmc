package tui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	m := InitModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return updated.(Model)
}

func TestSendRequest(t *testing.T) {
	var gotBody, gotContentType, gotHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		gotContentType = r.Header.Get("Content-Type")
		gotHeader = r.Header.Get("X-Test")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	m := newTestModel(t)
	m.urlInput.SetValue(server.URL)
	m.methodIndex = 1 // POST
	m.focusIndex = 2
	m.MainTabIndex = 0
	m.BodyModeIndex = 1 // json
	m.bodyEditor.SetValue(`{"a":1}`)
	m.headerEditor.SetValue("X-Test: yes")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if !m.loading {
		t.Fatal("expected loading to be true")
	}
	if cmd == nil {
		t.Fatal("expected a send command")
	}

	msg := cmd()
	done, ok := msg.(requestDoneMsg)
	if !ok {
		t.Fatalf("unexpected message type: %T", msg)
	}
	if done.err != nil {
		t.Fatalf("unexpected request error: %v", done.err)
	}

	updated, _ = m.Update(done)
	m = updated.(Model)

	if m.loading {
		t.Fatal("expected loading to be false")
	}
	if m.statusCode != http.StatusCreated {
		t.Fatalf("unexpected status code: %d", m.statusCode)
	}
	if m.response != `{"ok":true}` {
		t.Fatalf("unexpected response: %q", m.response)
	}
	if len(m.history) != 1 {
		t.Fatalf("expected one history entry, got %d", len(m.history))
	}
	if m.history[0].Method != "POST" || m.history[0].StatusCode != http.StatusCreated {
		t.Fatalf("unexpected history entry: %+v", m.history[0])
	}
	if gotBody != `{"a":1}` {
		t.Fatalf("unexpected request body: %q", gotBody)
	}
	if gotContentType != "application/json" {
		t.Fatalf("unexpected content type: %q", gotContentType)
	}
	if gotHeader != "yes" {
		t.Fatalf("unexpected X-Test header: %q", gotHeader)
	}
}

func TestSendRequestFormData(t *testing.T) {
	var gotBody, gotContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		gotContentType = r.Header.Get("Content-Type")
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	m := newTestModel(t)
	m.urlInput.SetValue(server.URL)
	m.methodIndex = 1
	m.focusIndex = 2
	m.MainTabIndex = 0
	m.BodyModeIndex = 0 // FormData
	m.bodyEditor.SetValue("key=value&key2=value2")

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("expected a send command")
	}
	done := cmd().(requestDoneMsg)
	if done.err != nil {
		t.Fatalf("unexpected request error: %v", done.err)
	}

	if gotBody != "key=value&key2=value2" {
		t.Fatalf("unexpected request body: %q", gotBody)
	}
	if gotContentType != "application/x-www-form-urlencoded" {
		t.Fatalf("unexpected content type: %q", gotContentType)
	}
}

func TestSendRequestMissingURL(t *testing.T) {
	m := newTestModel(t)
	m.focusIndex = 2

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if cmd != nil {
		t.Fatal("expected no command for missing URL")
	}
	if m.errMsg != "URL is required" {
		t.Fatalf("unexpected error message: %q", m.errMsg)
	}
}

func TestFocusCycling(t *testing.T) {
	m := newTestModel(t)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.focusIndex != 1 {
		t.Fatalf("expected focus 1, got %d", m.focusIndex)
	}
	if !m.urlInput.Focused() {
		t.Fatal("expected url input to be focused")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updated.(Model)
	if m.focusIndex != 0 {
		t.Fatalf("expected focus 0, got %d", m.focusIndex)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updated.(Model)
	if m.focusIndex != 7 {
		t.Fatalf("expected focus 7 after wrap, got %d", m.focusIndex)
	}
}

func TestQDoesNotQuitWhileTyping(t *testing.T) {
	m := newTestModel(t)
	m.focusIndex = 1
	m.syncFocus()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = updated.(Model)
	if cmd != nil {
		if _, isQuit := cmd().(tea.QuitMsg); isQuit {
			t.Fatal("did not expect quit while typing")
		}
	}
	if m.urlInput.Value() != "q" {
		t.Fatalf("expected url input to contain q, got %q", m.urlInput.Value())
	}

	m.focusIndex = 0
	m.syncFocus()
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected quit command outside inputs")
	}
	if _, isQuit := cmd().(tea.QuitMsg); !isQuit {
		t.Fatal("expected quit command outside inputs")
	}
}

func TestBodyModeList(t *testing.T) {
	m := newTestModel(t)
	m.focusIndex = 3

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if !m.showModeList {
		t.Fatal("expected mode list to open")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.BodyModeIndex != 1 {
		t.Fatalf("expected mode index 1, got %d", m.BodyModeIndex)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.showModeList {
		t.Fatal("expected mode list to close")
	}
	if !strings.Contains(m.bodyEditor.Placeholder, `"key"`) {
		t.Fatalf("expected json placeholder, got %q", m.bodyEditor.Placeholder)
	}
}

func TestEscFromEditor(t *testing.T) {
	m := newTestModel(t)
	m.MainTabIndex = 0
	m.focusIndex = 5
	m.syncFocus()

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.focusIndex != 3 {
		t.Fatalf("expected focus 3, got %d", m.focusIndex)
	}
}
