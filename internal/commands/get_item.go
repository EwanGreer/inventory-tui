package commands

import (
	"errors"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type StoreResultMsg struct {
	Results string
	Err     error
}

func (c *Commander) GetItemByCode(itemCode string) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(time.Second * 1)

		if itemCode == "12345" {
			return StoreResultMsg{Err: errors.New("failed to find this item")}
		}

		return StoreResultMsg{
			Results: fmt.Sprintf("Found data for: %s", itemCode),
		}
	}
}
