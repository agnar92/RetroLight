package main

import (
	"RetroLight/components/host"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// m := NewManager()
	h := host.NewHost()
	p := tea.NewProgram(h)
	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
