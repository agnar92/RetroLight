package host

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Host struct {
	ip     string
	mac    string
	name   string
	online bool
	resp   string
}

type BackToListMsg struct{}

type ShowHostMsg struct {
	Host Host
}

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			Bold(true)

	ipStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8"))

	onlineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")) // green
	offlineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")) // red
	unknownStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")) // y
)

var boxStyle = lipgloss.NewStyle().
	Padding(0, 1).
	Margin(0, 1).
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("7"))

func (h *Host) findOnlineHost(baseCIDR string, port string) {
	wg := sync.WaitGroup{}
	client := &http.Client{
		Timeout: 5 * time.Second, // Set timeout to 5 seconds
	}
	found := make(chan string, 254)

	for i := 1; i <= 254; i++ {
		ip := fmt.Sprintf("%s.%d", baseCIDR, i)
		url := fmt.Sprintf("http://%s/info", net.JoinHostPort(ip, fmt.Sprintf("%d", port)))

		wg.Add(1)
		go func(url, ip string) {
			defer wg.Done()
			resp, err := client.Get(url)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				found <- ip
			}

		}(url, ip)
	}

	go func() {
		wg.Wait()
		close(found)
	}()

	for ip := range found {
		h.ip = ip
		h.online = true
		// Here you can add logic to fetch MAC address and name if needed
		break // Stop after finding the first online host
	}
}

func (h *Host) CheckHost() {
	h.ip = "192.168.0.102"
	h.mac = "1:1:1:1"
	h.name = "Jaworscy"
	h.online = false
}

func NewHost() *Host {
	return &Host{}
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
	// h.CheckHost()
	h.findOnlineHost("192.168.0", "8080")
	return nil
}

func (h Host) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// When I hit back button or esc in host detail view, it should go back to host list view

	switch msg := msg.(type) {
	// When I hit back button or esc in host detail view, it should go back to host list view

	case tea.WindowSizeMsg:
		boxStyle = boxStyle.Width(msg.Width / 2).Height(msg.Height / 2).Blink(true)
		return h, nil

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
	status := offlineStyle.Render("Offline")
	if h.online {
		status = onlineStyle.Render("Online")
	}
	// return fmt.Sprintf("%s | %s | %s", status, h.ip, h.mac)
	join := lipgloss.JoinVertical(
		lipgloss.Center,
		titleStyle.Render("Jaworscy"),
		ipStyle.Render(h.ip),
		status,
	)
	return boxStyle.Render(join)
}
