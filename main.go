package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cartosys/webcam-qr-scanner/internal/capture"
	"github.com/cartosys/webcam-qr-scanner/internal/ui"
)

func main() {
	device := "/dev/video0"
	if len(os.Args) > 1 {
		device = os.Args[1]
	}

	cam, err := capture.New(device)
	if err != nil {
		fmt.Fprintf(os.Stderr, "webcam: %v\n", err)
		os.Exit(1)
	}
	defer cam.Close()

	if err := cam.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "webcam start: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(
		ui.NewModel(cam.Frames()),
		tea.WithAltScreen(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tui: %v\n", err)
		os.Exit(1)
	}
}
