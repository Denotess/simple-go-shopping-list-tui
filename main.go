package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices   []string         // items on the to do list
	cursor    int              // which to do list item our cursor is pointing at
	selected  map[int]struct{} // which to do items are selected
	textinput textinput.Model  // text to add
	err       error            // error
	inputMode bool             // check if in input mode
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Grocery"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 20
	return model{
		// to do list (gorcery list)
		choices: []string{"Buy carrots", "Buy celery", "Buy Kohlrabi"},

		// A map which indicates which choices are selected. We're using
		// the  map like a mathematical set. The keys refer to the indexes
		// of the `choices` slice, above.
		selected:  make(map[int]struct{}),
		textinput: ti,
		err:       nil,
		inputMode: false,
	}
}
func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg: // check if key press
		switch msg.String() { // value of key press
		case "ctrl+c", "q": // exit program
			return m, tea.Quit
		case "up", "k": // move cursor up
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j": // move cursor down
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case "i":
			m.inputMode = true
			return m, nil
		}
	}
	if m.inputMode == true {
		ti, cmd := m.textinput.Update(msg)
		m.textinput = ti
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
			val := m.textinput.Value()
			m.choices = append(m.choices, val)
			m.textinput.SetValue("")
			m.inputMode = false
		}
		return m, cmd
	}
	return m, nil
}

func (m model) View() string {
	if m.inputMode == false {
		s := "What should we buy at the market? \n"
		s += "Would you like to add anything to the list? press [i]\n\n"

		for i, choice := range m.choices {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
			}
			checked := " "
			if _, ok := m.selected[i]; ok {
				checked = "y"
			}
			s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
		}
		s += "\nPress q to quit.\n"
		return s

	} else {
		s := "What would you like to add to the list?\n\n" + "Input:" + m.textinput.View()
		return s

	}

}
