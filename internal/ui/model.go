package ui

import (
	"fmt"
	"image"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cartosys/webcam-qr-scanner/internal/render"
)

type frameMsg image.Image
type errMsg error

type Model struct {
	frameChan  <-chan image.Image
	lastFrame  image.Image
	rendered   string
	width      int
	height     int
	frameCount int
	err        error
}

func NewModel(frameChan <-chan image.Image) Model {
	return Model{frameChan: frameChan}
}

func waitForFrame(ch <-chan image.Image) tea.Cmd {
	return func() tea.Msg {
		frame, ok := <-ch
		if !ok {
			return errMsg(fmt.Errorf("webcam stream closed"))
		}
		return frameMsg(frame)
	}
}

func (m Model) Init() tea.Cmd {
	return waitForFrame(m.frameChan)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.lastFrame != nil {
			m.rendered = m.renderFrame(m.lastFrame)
		}

	case frameMsg:
		m.frameCount++
		m.lastFrame = image.Image(msg)
		if m.width > 2 && m.height > 4 {
			m.rendered = m.renderFrame(m.lastFrame)
		}
		return m, waitForFrame(m.frameChan)

	case errMsg:
		m.err = msg
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) renderFrame(img image.Image) string {
	// inner panel: width-2 cols (border), (height-4)*2 pixel rows (border + status)
	return render.ImageToHalfBlocks(img, m.width-2, (m.height-4)*2)
}

var (
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("205")).
			Bold(true)
)

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("error: %v\n\nPress q to quit.", m.err)
	}
	if m.rendered == "" {
		return "Initializing webcam…\n\nPress q to quit."
	}

	panel := panelStyle.Width(m.width - 2).Render(m.rendered)
	status := statusStyle.Render(
		fmt.Sprintf("%s  frame %-6d  press q to quit",
			labelStyle.Render("◉ LIVE"), m.frameCount),
	)
	return panel + "\n" + status
}
