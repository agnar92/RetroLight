package host

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type ListHosts struct {
	hosts  list.Model
	width  int
	height int
}

func New() *ListHosts {
	return &ListHosts{}
}

func (hl *ListHosts) initHosts(width, height int) {
	hl.hosts = list.New([]list.Item{}, list.NewDefaultDelegate(), width, height)
	hl.hosts.Title = "Hosts"

	listOfHost := []Host{
		{ip: "192.168.1.1", mac: "AA:BB:CC:DD:EE:FF", name: "Router", online: true},
		{ip: "192.168.1.2", mac: "11:22:33:44:55:66", name: "Laptop", online: false},
		{ip: "192.168.1.3", mac: "77:88:99:AA:BB:CC", name: "Smartphone", online: true},
	}

	for idx, item := range listOfHost {
		if item.online {
			hl.hosts.InsertItem(idx, item)
		}
	}
}

func (hl ListHosts) Init() tea.Cmd {
	return nil
}

func (hl ListHosts) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	fmt.Printf("ListHosts received message: %T\n", msg) // Debugging output

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		fmt.Printf("Window size message: width=%d, height=%d\n", msg.Width, msg.Height) // Debugging output
		hl.initHosts(msg.Width, msg.Height)
		return hl, nil

	case tea.KeyMsg:
		fmt.Printf("Key pressed: %s\n", msg.String()) // Debugging output
		switch msg.String() {
		case "q":
			return hl, tea.Quit

		case "enter":
			if hl.hosts.SelectedItem() != nil {
				if host, ok := hl.hosts.SelectedItem().(Host); ok {
					// fmt.Printf("Selected host: %v\n", host) // Debugging output
					// return hl, func() tea.Msg { return ShowHostMsg{Host: host} }
					return host, nil
				}
			}
			return hl, nil
		}
	}

	var cmd tea.Cmd
	hl.hosts, cmd = hl.hosts.Update(msg)
	return hl, cmd
}

func (hl ListHosts) View() string {
	return hl.hosts.View()
}
