package main

import (
	"RetroLight/components/host"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type sessionState int

const (
	ViewList sessionState = iota
	HostView
)

type Manager struct {
	state     sessionState
	listModel *host.ListHosts
	host      host.Host
}

func NewManager() *Manager {
	return &Manager{
		state:     ViewList,
		listModel: host.New(),
		host:      host.Host{},
	}
}

func (m Manager) Init() tea.Cmd {
	return nil
}

func (m *Manager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	fmt.Printf("Manager received message: %T\n", msg) // Debugging output

	switch msg := msg.(type) {
	case host.ShowHostMsg:
		fmt.Printf("Switching to HostView with host: %v\n", msg.Host) // Debugging output
		m.host = msg.Host
		m.state = HostView
		return m, nil
	case host.BackToListMsg:
		fmt.Println("Switching back to ViewList") // Debugging output
		m.state = ViewList
		return m, nil
	}

	switch m.state {
	case ViewList:
		fmt.Println("Updating ListHosts in ViewList state") // Debugging output
		updatedModel, cmd := m.listModel.Update(msg)
		if updatedList, ok := updatedModel.(*host.ListHosts); ok {
			m.listModel = updatedList
		}
		return m, cmd
	case HostView:
		fmt.Println("Updating Host in HostView state") // Debugging output
		_, cmd := m.host.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Manager) View() string {
	switch m.state {
	case ViewList:
		if m.listModel != nil {
			return m.listModel.View()
		}
	case HostView:
		return m.host.View()
	}
	return ""
}
