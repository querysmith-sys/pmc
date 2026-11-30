package tui

import (
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {

	if m.width < 60 || m.height < 20 {
		return "Terminal too small"
	}

	top := m.renderTopPanels()
	requestBar := m.renderRequestBar()
	tabs := m.renderTabs()
	tabContent := m.renderTabContent()
	list := m.renderBodyModeList()
	help := mutedText.Render("tab: next · shift+tab: prev · enter: select/send · ctrl+s: send · ctrl+o: body mode · esc: back · q: quit")

	// combine layout
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		top,
		requestBar,
		tabs,
		list,
		tabContent,
		help,
	)

	// center it inside terminal
	centered := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Top,
		content,
	)

	return centered
}
