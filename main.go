package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/egreerdp/inventory-tui/internal/commands"
	"github.com/egreerdp/inventory-tui/internal/messages"
	"github.com/egreerdp/inventory-tui/internal/models/details"
	"github.com/go-faker/faker/v4"
)

type model struct {
	t                    table.Model
	items                []*InventoryItem
	details              details.Model
	lastHighlightedIndex int
}

func initialModel() model {
	commander := commands.NewCommander()

	cols := []table.Column{
		{Title: "Name", Width: 20},
		{Title: "Item Code", Width: 15},
	}

	var itemsData []*InventoryItem
	for range 10 {
		itemsData = append(itemsData, &InventoryItem{
			Name:     faker.Word(),
			ItemCode: fmt.Sprintf("%d", rand.Intn(99999)),
		},
		)
	}

	rows := make([]table.Row, len(itemsData))
	for i, item := range itemsData {
		rows[i] = table.Row{item.Name, item.ItemCode}
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	detailsStyle := lipgloss.NewStyle().
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63"))

	dm := details.Model{
		Style:     detailsStyle,
		Commander: commander,
	}

	return model{
		t:                    t,
		items:                itemsData,
		details:              dm,
		lastHighlightedIndex: -1,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var lookupCmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
		}
	case tea.WindowSizeMsg:
		m.t.SetWidth(msg.Width - details.DetailsPanelContentWidth)
		m.t.SetHeight(msg.Height - 5)
	}

	var tableCmd tea.Cmd
	m.t, tableCmd = m.t.Update(msg)

	var detailsCmd tea.Cmd
	m.details, detailsCmd = m.details.Update(msg)

	currentIndex := m.t.Cursor()
	if m.indexHadChanged(currentIndex) && currentIndex >= 0 && currentIndex < len(m.items) {
		m.lastHighlightedIndex = currentIndex
		invItem := m.items[currentIndex]

		lookupCmd = messages.NewLoadItemDetailsCmd(invItem.ItemCode)
	}

	return m, tea.Batch(tableCmd, lookupCmd, detailsCmd)
}

func (m model) View() string {
	var detailsBuilder strings.Builder
	detailsBuilder.WriteString("--- Details Panel ---\n\n")

	tableView := m.t.View()
	detailsView := m.details.View()

	return lipgloss.JoinHorizontal(lipgloss.Center, tableView, detailsView)
}

func (m model) indexHadChanged(currentIndex int) bool {
	return currentIndex != m.lastHighlightedIndex
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatalf("Run: %s", err)
		os.Exit(1)
	}
}
