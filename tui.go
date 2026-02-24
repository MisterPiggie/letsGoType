package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)




type Model struct {
	Text	string
	Input 	[]rune
	Start	time.Time
	Started bool
	Done 	bool
	Width	int
	Height	int
}

var (
	correctStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	incorrectStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	pendingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursorStyle = lipgloss.NewStyle().Underline(true)
)



func (m Model) Init() tea.Cmd {
	return nil
}


func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height= msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.Done {
			if msg.Type == tea.KeyEsc || msg.Type == tea.KeyCtrlC {
				return m, tea.Quit
			}
			return m, nil
		}

		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			return m, tea.Quit

		case tea.KeyBackspace:
			if len(m.Input) > 0 {
				m.Input = m.Input[:len(m.Input)-1]
			}
		case tea.KeyEnter:
			if !m.Started {
				m.Started = true 
				m.Start = time.Now()
			}

			m.Input = append(m.Input, '\n')
			if len(m.Input) >= len([]rune(m.Text)) {
				m.Done = true
			}
		case tea.KeyRunes:
			if !m.Started {
				m.Started = true 
				m.Start = time.Now()
			}

			m.Input = append(m.Input, msg.Runes[0])
			if len(m.Input) >= len([]rune(m.Text)) {
				m.Done = true
			}
		case tea.KeySpace:
			if  !m.Started {
				m.Started = true 
				m.Start = time.Now()
			}

			m.Input = append(m.Input, ' ')
			if len(m.Input) >= len([]rune(m.Text)) {
				m.Done = true
			}




		}

	}
	return m, nil
}


func (m Model) View() string {
	runes := []rune(m.Text) 
	var sb strings.Builder

	sb.WriteString("\n Type the following: \n\n")

	lines := strings.Split(m.Text, "\n")

	charIndex := 0

    for _, line := range lines {
        sb.WriteString("  ")
        for _, ch := range []rune(line) {
            if charIndex < len(m.Input) {
                if m.Input[charIndex] == ch {
                    sb.WriteString(correctStyle.Render(string(ch)))
                } else {
                    sb.WriteString(incorrectStyle.Render(string(ch)))
                }
            } else if charIndex == len(m.Input) {
                sb.WriteString(cursorStyle.Render(string(ch)))
            } else {
                sb.WriteString(pendingStyle.Render(string(ch)))
            }
            charIndex++
        }

        // handle the newline character itself
        if charIndex < len(runes) { // there's a \n here in the text
            if charIndex < len(m.Input) {
                if m.Input[charIndex] == '\n' {
                    sb.WriteString(correctStyle.Render("↵"))
                } else {
                    sb.WriteString(incorrectStyle.Render("↵"))
                }
            } else if charIndex == len(m.Input) {
                sb.WriteString(cursorStyle.Render("↵")) // show cursor on newline
            } else {
                sb.WriteString(pendingStyle.Render("↵"))
            }
            charIndex++ // move past the \n
        }

        sb.WriteString("\n")
    }
	if m.Done {
		elapsed := time.Since(m.Start).Seconds()
		words := float64(len(strings.Fields(m.Text)))
		wpm := (words / elapsed) *60 

		mistakes := 0 
		for i, ch := range m.Input {
			if i < len(runes) && ch != runes[i] {
				mistakes++
			}
		}
		sb.WriteString(fmt.Sprintf(
			"✓ Done! WPM: %.0f | Errors: %d | Time: %.1fs\n\n  Press Esc to quit.\n",
			wpm, mistakes, elapsed,
		))
	} else {
		sb.WriteString("Press Esc to quit\n")
	}


	return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, sb.String(),)
}

func main() {
	m := Model{
		Text: "The quick brown fox\njumps over the lazy dog.",
	}
	p := tea.NewProgram(m, tea.WithAltScreen()) // полноэкранный режим
	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
