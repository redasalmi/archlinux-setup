package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type filesystem struct {
	id          string
	name        string
	description string
}

type model struct {
	choices  []filesystem
	cursor   int
	selected string
	screen   string
}

func initialModel() model {
	return model{
		choices: []filesystem{
			{id: "ext4", name: "ext4", description: "Stable default filesystem"},
			{id: "btrfs", name: "btrfs", description: "Snapshots and subvolumes"},
		},
		cursor:   0,
		selected: "ext4",
		screen:   "filesystem",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		// The enter key and the space bar select the selected state for the
		// item that the cursor is pointing at.
		case "space":
			m.selected = m.choices[m.cursor].id

		case "enter":
			m.selected = m.choices[m.cursor].id
			m.screen = "congrats!"
			return m, nil
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m model) View() tea.View {
	if m.screen == "filesystem" {
		// The header
		s := "choose your filesystem?\n\n"

		// Iterate over our choices
		for i, choice := range m.choices {

			// Is the cursor pointing at this choice?
			cursor := " " // no cursor
			if m.cursor == i {
				cursor = ">" // cursor!
			}

			// Is this choice selected?
			checked := " " // not selected
			if m.selected == choice.id {
				checked = "x" // selected!
			}

			// Render the row
			s += fmt.Sprintf("%s [%s] %s %s\n", cursor, checked, choice.name, choice.description)
		}

		// The footer
		s += "\nPress q to quit.\n"

		// Send the UI for rendering
		return tea.NewView(s)
	}

	s := fmt.Sprintf("congrats! you selected: %s", m.selected)

	return tea.NewView(s)
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
