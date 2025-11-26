package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	name string
	args []string
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() string {
	return fmt.Sprintf(
		"Hello %s\nArgs: %v\nPress any key to exit.",
		m.name,
		m.args)
}

func main() {
	name := flag.String("name", "World", "name to greet")
	flag.Parse()

	p := tea.NewProgram(model{name: *name, args: flag.Args()})
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
