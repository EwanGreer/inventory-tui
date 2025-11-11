package messages

import tea "github.com/charmbracelet/bubbletea"

type LoadItemDetailsMsg struct {
	ItemCode string
}

func NewLoadItemDetailsCmd(itemCode string) tea.Cmd {
	return func() tea.Msg {
		return LoadItemDetailsMsg{ItemCode: itemCode}
	}
}
