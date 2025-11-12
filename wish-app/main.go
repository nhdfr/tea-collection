package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	ti textinput.Model
}

func initialModel() model {
	ti := textinput.New()
	ti.Focus()
	ti.Placeholder = "John Carmack"
	ti.Width = 20

	return model{
		ti,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if val, ok := msg.(tea.KeyMsg); ok {
		key := val.String()

		if key == "ctrl+c" {
			// fmt.Printf("type of %T\n", key)
			return m, tea.Quit
		}

		if key == "enter" {
			os.WriteFile("input.txt", []byte(m.ti.Value()), 0644)
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd

}

func (m model) View() string {
	output := fmt.Sprintf("what is your name?\n\n%v", m.ti.View())
	return output
}

func main() {
	P := tea.NewProgram(initialModel(), tea.WithAltScreen())
	P.Run()

	if _, err := P.Run(); err != nil {
		log.Fatal(err)
	}
}
