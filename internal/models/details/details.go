package details

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/egreerdp/inventory-tui/internal/commands"
	"github.com/egreerdp/inventory-tui/internal/messages"
)

const DetailsPanelContentWidth = 30

type Model struct {
	isLoading bool
	dbError   error
	dbResults string
	Style     lipgloss.Style
	Commander *commands.Commander
	width     int
	height    int
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
		}
	case tea.WindowSizeMsg:
		m.Style = m.Style.
			Width(DetailsPanelContentWidth).
			Height(msg.Height - 5)

		m.width = msg.Width
		m.height = msg.Height
	case messages.LoadItemDetailsMsg:
		m.isLoading = true
		m.dbError = nil
		m.dbResults = ""

		return m, m.Commander.GetItemByCode(msg.ItemCode)
	case commands.StoreResultMsg:
		m.isLoading = false

		if msg.Err != nil {
			m.dbError = msg.Err
			return m, nil
		}

		m.dbResults = msg.Results
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	var viewBuilder strings.Builder

	return viewBuilder.String()
}
