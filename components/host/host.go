package host

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type Host struct {
	ip     string
	mac    string
	name   string
	online bool
}

type BackToListMsg struct{}

type ShowHostMsg struct {
	Host Host
}

func (h Host) FilterValue() string {
	return h.name
}

func (h Host) Title() string {
	return h.name
}

func (h Host) Description() string {
	return fmt.Sprintf("%t %s | %s", h.online, h.ip, h.mac)
}

func (h Host) Init() tea.Cmd {
	return nil
}

func (h Host) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// When I hit back button or esc in host detail view, it should go back to host list view

	switch msg := msg.(type) {
	// When I hit back button or esc in host detail view, it should go back to host list view

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "backspace":
			// Logic to go back to host list view can be added here
			return h, func() tea.Msg { return BackToListMsg{} }
		case "q":
			return h, tea.Quit
		}
	}
	return h, nil
}

func (h Host) View() string {
	status := "Offline"
	if h.online {
		status = "Online"
	}
	return fmt.Sprintf("%s | %s | %s", status, h.ip, h.mac)
}
