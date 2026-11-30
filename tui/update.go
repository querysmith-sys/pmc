package tui

import (
	"io"
	"strings"

	"pmc/internal/executor"
	"pmc/internal/headers"

	tea "github.com/charmbracelet/bubbletea"
)

const focusCount = 8

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) syncFocus() {
	if m.focusIndex == 1 {
		m.urlInput.Focus()
	} else {
		m.urlInput.Blur()
	}

	editorActive := m.focusIndex == 5 && !m.showModeList
	if m.MainTabIndex == 0 {
		if editorActive {
			m.bodyEditor.Focus()
		} else {
			m.bodyEditor.Blur()
		}
		m.headerEditor.Blur()
	} else {
		if editorActive {
			m.headerEditor.Focus()
		} else {
			m.headerEditor.Blur()
		}
		m.bodyEditor.Blur()
	}
}

func (m *Model) updatePlaceholder() {
	switch m.BodyModeTab[m.BodyModeIndex] {
	case "json":
		m.bodyEditor.Placeholder = "{\n  \"key\": \"value\"\n}"
	default:
		m.bodyEditor.Placeholder = "key=value&key2=value2"
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.bodyEditor.SetWidth(80)
		m.headerEditor.SetWidth(80)
		m.responseView.Width = 50
		m.responseView.Height = 9
		return m, nil

	case requestDoneMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			m.response = ""
			m.status = ""
			m.statusCode = 0
			m.timeTaken = 0
			m.responseView.SetContent("")
			return m, nil
		}

		m.errMsg = ""
		m.response = msg.result.Body
		m.status = msg.result.Status
		m.statusCode = msg.result.StatusCode
		m.timeTaken = msg.result.TimeTaken
		m.responseView.SetContent(msg.result.Body)
		m.responseView.GotoTop()
		m.history = append([]HistoryEntry{{
			Method:     msg.method,
			URL:        msg.url,
			StatusCode: msg.result.StatusCode,
			TimeTaken:  msg.result.TimeTaken,
		}}, m.history...)
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	// the body mode list captures navigation while it is open
	if m.showModeList {
		switch msg.String() {
		case "up", "k":
			if m.BodyModeIndex > 0 {
				m.BodyModeIndex--
			}
		case "down", "j":
			if m.BodyModeIndex < len(m.BodyModeTab)-1 {
				m.BodyModeIndex++
			}
		case "enter":
			m.showModeList = false
			m.updatePlaceholder()
			m.syncFocus()
		case "esc":
			m.showModeList = false
			m.syncFocus()
		}
		return m, nil
	}

	typing := m.focusIndex == 1 || m.focusIndex == 5
	if msg.String() == "q" && !typing {
		return m, tea.Quit
	}

	switch msg.String() {
	case "tab":
		m.focusIndex = (m.focusIndex + 1) % focusCount
		m.syncFocus()
		return m, nil
	case "shift+tab":
		m.focusIndex = (m.focusIndex - 1 + focusCount) % focusCount
		m.syncFocus()
		return m, nil
	case "left":
		switch m.focusIndex {
		case 0:
			m.methodIndex = (m.methodIndex - 1 + len(m.methods)) % len(m.methods)
		case 3, 4:
			m.MainTabIndex = 0
			m.focusIndex = 3
			m.syncFocus()
		}
		return m, nil
	case "right":
		switch m.focusIndex {
		case 0:
			m.methodIndex = (m.methodIndex + 1) % len(m.methods)
		case 3, 4:
			m.MainTabIndex = 1
			m.focusIndex = 4
			m.syncFocus()
		}
		return m, nil
	case "enter":
		switch m.focusIndex {
		case 1, 2:
			if m.loading {
				return m, nil
			}
			cmd = m.sendRequest()
			return m, cmd
		case 3:
			m.MainTabIndex = 0
			m.showModeList = true
			m.syncFocus()
			return m, nil
		case 4:
			m.MainTabIndex = 1
			m.focusIndex = 5
			m.syncFocus()
			return m, nil
		}
	case "ctrl+s":
		if !m.loading {
			cmd = m.sendRequest()
			return m, cmd
		}
	case "ctrl+o":
		if m.MainTabIndex == 0 {
			m.showModeList = true
			m.syncFocus()
			return m, nil
		}
	case "esc":
		if m.focusIndex == 5 {
			if m.MainTabIndex == 0 {
				m.focusIndex = 3
			} else {
				m.focusIndex = 4
			}
			m.syncFocus()
			return m, nil
		}
	}

	switch m.focusIndex {
	case 1:
		m.urlInput, cmd = m.urlInput.Update(msg)
	case 5:
		if m.MainTabIndex == 0 {
			m.bodyEditor, cmd = m.bodyEditor.Update(msg)
		} else {
			m.headerEditor, cmd = m.headerEditor.Update(msg)
		}
	case 7:
		m.responseView, cmd = m.responseView.Update(msg)
	}

	return m, cmd
}

func (m *Model) buildRequest() (io.Reader, map[string]string, error) {
	headerData, err := headers.ParseLines(m.headerEditor.Value())
	if err != nil {
		return nil, nil, err
	}

	var body io.Reader
	if m.methods[m.methodIndex] != "GET" {
		bodyStr := strings.TrimSpace(m.bodyEditor.Value())
		if bodyStr != "" {
			body = strings.NewReader(bodyStr)
			if !hasHeader(headerData, "Content-Type") {
				if m.BodyModeTab[m.BodyModeIndex] == "FormData" {
					headerData["Content-Type"] = "application/x-www-form-urlencoded"
				} else {
					headerData["Content-Type"] = "application/json"
				}
			}
		}
	}

	return body, headerData, nil
}

func (m *Model) sendRequest() tea.Cmd {
	url := strings.TrimSpace(m.urlInput.Value())
	if url == "" {
		m.errMsg = "URL is required"
		return nil
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://" + url
		m.urlInput.SetValue(url)
	}

	body, headerData, err := m.buildRequest()
	if err != nil {
		m.errMsg = err.Error()
		return nil
	}

	method := m.methods[m.methodIndex]
	m.errMsg = ""
	m.loading = true

	return func() tea.Msg {
		result, err := executor.Executor(method, url, body, headerData)
		return requestDoneMsg{method: method, url: url, result: result, err: err}
	}
}

func hasHeader(h map[string]string, name string) bool {
	for k := range h {
		if strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}
