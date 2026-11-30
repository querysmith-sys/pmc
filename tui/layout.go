package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var normalBox = lipgloss.NewStyle().
	Border(lipgloss.NormalBorder())

var focusedBox = lipgloss.NewStyle().
	Border(lipgloss.ThickBorder()).
	BorderForeground(lipgloss.Color("205"))

var mutedText = lipgloss.NewStyle().
	Foreground(lipgloss.Color("240"))

var errorText = lipgloss.NewStyle().
	Foreground(lipgloss.Color("196"))

func (m Model) renderTopPanels() string {
	historyStyle := normalBox
	if m.focusIndex == 6 {
		historyStyle = focusedBox
	}
	history := historyStyle.
		Width(26).
		Height(12).
		PaddingLeft(1).
		Render(m.renderHistory())

	responseStyle := normalBox
	if m.focusIndex == 7 {
		responseStyle = focusedBox
	}
	response := responseStyle.
		Width(54).
		Height(12).
		PaddingLeft(1).
		Render(m.renderResponse())

	topPanels := lipgloss.JoinHorizontal(
		lipgloss.Top,
		history,
		response,
	)
	return topPanels
}

func (m Model) renderHistory() string {
	if len(m.history) == 0 {
		return mutedText.Render("No requests yet")
	}

	var items strings.Builder
	limit := len(m.history)
	if limit > 5 {
		limit = 5
	}
	for _, entry := range m.history[:limit] {
		line := fmt.Sprintf("%s %d %s", entry.Method, entry.StatusCode, entry.TimeTaken.Round(time.Millisecond))
		items.WriteString(line)
		items.WriteString("\n")
		items.WriteString("  " + truncate(entry.URL, 20))
		items.WriteString("\n")
	}
	return strings.TrimRight(items.String(), "\n")
}

func (m Model) renderResponse() string {
	if m.errMsg != "" {
		return errorText.Render("Error: " + m.errMsg)
	}
	if m.loading {
		return mutedText.Render("Sending request...")
	}
	if m.statusCode == 0 && m.response == "" {
		return mutedText.Render("No response yet")
	}

	status := m.status
	if status == "" {
		status = fmt.Sprintf("%d", m.statusCode)
	}
	statusStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	if m.statusCode >= 400 {
		statusStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	}
	statusLine := statusStyle.Render(fmt.Sprintf("%s · %s", status, m.timeTaken.Round(time.Millisecond)))

	return lipgloss.JoinVertical(
		lipgloss.Left,
		statusLine,
		m.responseView.View(),
	)
}

func (m Model) renderRequestBar() string {
	// button style
	sendStyle := normalBox
	if m.focusIndex == 2 {
		sendStyle = focusedBox
	}
	sendLabel := "Send"
	if m.loading {
		sendLabel = "Sending"
	}
	sendButton := sendStyle.
		Padding(0, 1).
		Render(sendLabel)

	// method stylr
	methodStyle := normalBox
	if m.focusIndex == 0 {
		methodStyle = focusedBox
	}

	urlBox := normalBox.Render(m.urlInput.View())
	if m.focusIndex == 1 {
		urlBox = focusedBox.Render(m.urlInput.View())
	}

	methodBox := methodStyle.
		Width(6).
		Render(m.methods[m.methodIndex])

	// combine button and input and method
	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		methodBox,
		"",
		urlBox,
		"",
		sendButton,
	)
	requestBarStyle := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Width(82).PaddingLeft(1)
	requestBar := requestBarStyle.Render(content)
	return requestBar
}

func (m Model) renderTabs() string {
	activeTab := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))

	tab1Style := normalBox
	if m.focusIndex == 3 {
		tab1Style = focusedBox
	}
	tab1Label := "Body"
	if m.MainTabIndex == 0 {
		tab1Label = activeTab.Render("Body")
	}
	tab1 := tab1Style.
		Padding(0, 1).
		Render(tab1Label)

	tab2Style := normalBox
	if m.focusIndex == 4 {
		tab2Style = focusedBox
	}
	tab2Label := "Header"
	if m.MainTabIndex == 1 {
		tab2Label = activeTab.Render("Header")
	}
	tab2 := tab2Style.
		Padding(0, 1).
		Render(tab2Label)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		tab1,
		tab2,
	)
}

func (m Model) renderTabContent() string {
	tabContentStyle := normalBox
	if m.focusIndex == 5 {
		tabContentStyle = focusedBox
	}

	content := m.bodyEditor.View()
	if m.MainTabIndex == 1 {
		content = m.headerEditor.View()
	}

	tabContent := tabContentStyle.Width(82).Height(4).PaddingLeft(1).Render(content)
	return tabContent
}

func (m Model) renderBodyModeList() string {
	style := lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(lipgloss.Color("#00FFFF")).
		Bold(true)

	selectedStyle := lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(lipgloss.Color("#FFD700")).
		Bold(true)

	var items strings.Builder

	if m.showModeList {
		for i, item := range m.BodyModeTab {
			if i == m.BodyModeIndex {
				items.WriteString(selectedStyle.Render("> "+item) + "\n")
			} else {
				items.WriteString(style.Render("  "+item) + "\n")
			}
		}
	}

	return items.String()
}

func truncate(s string, width int) string {
	runes := []rune(s)
	if len(runes) <= width {
		return s
	}
	if width <= 1 {
		return string(runes[:width])
	}
	return string(runes[:width-1]) + "…"
}
