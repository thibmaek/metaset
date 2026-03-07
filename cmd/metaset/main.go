package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"

	"thibmaek/metaset/internal/app"
	"thibmaek/metaset/internal/config"
)

func main() {
	// Load .env if present; ignore error so the app runs without a .env file.
	_ = godotenv.Load()

	cfg := config.Load()
	scanPath := "."
	if len(os.Args) > 1 {
		scanPath = os.Args[1]
	}

	info, err := os.Stat(scanPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "path error: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "path error: %s is not a directory\n", scanPath)
		os.Exit(1)
	}

	m, err := app.NewModel(cfg, scanPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init error: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
		os.Exit(1)
	}
}
