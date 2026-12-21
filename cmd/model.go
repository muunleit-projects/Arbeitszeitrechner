package main

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	azr "github.com/muunleit-projects/Arbeitszeitrechner"
)

const fensterTitel = "Arbeitszeitrechner"

type state int

const (
	stateInput state = iota
	stateDisplay
)

// tickMsg kommt einmal pro Minute. gen ordnet ihn einer Berechnung zu, damit
// nach einem Neustart keine zweite Tick-Kette parallel läuft.
type tickMsg struct {
	gen int
	t   time.Time
}

type model struct {
	state      state
	textInput  textinput.Model
	ziele      []azr.Ziel
	now        func() time.Time
	configPfad string

	beginn time.Time
	jetzt  time.Time
	gen    int
	err    error

	isDark bool
	styles styles
}

func newModel(ziele []azr.Ziel, now func() time.Time, configPfad string) model {
	ti := textinput.New()
	ti.Placeholder = "hh:mm"
	ti.CharLimit = 5
	ti.SetWidth(10)
	ti.Focus()

	m := model{
		state:      stateInput,
		textInput:  ti,
		ziele:      ziele,
		now:        now,
		configPfad: configPfad,
	}
	m.setDark(true)

	return m
}

func (m *model) setDark(isDark bool) {
	m.isDark = isDark
	m.styles = newStyles(isDark)
	m.textInput.SetStyles(m.styles.input)
}

func tick(gen int) tea.Cmd {
	return tea.Every(time.Minute, func(t time.Time) tea.Msg {
		return tickMsg{gen: gen, t: t}
	})
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tea.RequestBackgroundColor)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.setDark(msg.IsDark())

		return m, nil

	case tickMsg:
		if m.state != stateDisplay || msg.gen != m.gen {
			return m, nil
		}

		m.jetzt = m.now()

		return m, tick(m.gen)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		}

		switch m.state {
		case stateInput:
			if msg.String() == "enter" {
				return m.berechne()
			}

		case stateDisplay:
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "r":
				m.state = stateInput
				m.textInput.Reset()

				return m, nil
			}
		}
	}

	if m.state != stateInput {
		return m, nil
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)

	return m, cmd
}

func (m model) berechne() (tea.Model, tea.Cmd) {
	u, err := azr.ParseUhrzeit(m.textInput.Value())
	if err != nil {
		m.err = err

		return m, nil
	}

	m.jetzt = m.now()
	m.beginn = azr.Beginn(m.jetzt, u)
	m.state = stateDisplay
	m.err = nil
	m.gen++

	return m, tick(m.gen)
}

func (m model) View() tea.View {
	st := m.styles

	var s strings.Builder

	s.WriteString(st.title.Render(fensterTitel))
	s.WriteString("\n")

	switch m.state {
	case stateInput:
		s.WriteString(st.subtitle.Render("Arbeitszeit berechnen"))
		s.WriteString("\n\n")
		s.WriteString(st.prompt.Render("Wann hast du eingecheckt?"))
		s.WriteString("\n\n  ")
		s.WriteString(m.textInput.View())
		s.WriteString("\n")

		if m.err != nil {
			s.WriteString("\n")
			s.WriteString(st.errorBox.Render("Fehler: " + m.err.Error()))
			s.WriteString("\n")
		}

		s.WriteString("\n")
		s.WriteString(st.help.Render("Format: hh:mm (auch 8.12 oder 812)  •  " +
			st.key.Render("Enter") + " bestätigen  •  " + st.key.Render("Esc") + " beenden"))
		s.WriteString("\n\n")
		s.WriteString(st.dim.Render("Einstellungen: " + m.configPfad))

	case stateDisplay:
		s.WriteString(st.subtitle.Render("Deine Arbeitszeiten"))
		s.WriteString("\n\n")
		s.WriteString(m.tabelle())
		s.WriteString("\n\n")
		s.WriteString(st.help.Render(st.key.Render("r") + " neue Eingabe  •  " +
			st.key.Render("q") + " beenden  •  aktualisiert sich jede Minute"))
	}

	s.WriteString("\n")
	s.WriteString(st.dim.Render(version))

	v := tea.NewView(lipgloss.NewStyle().Padding(1, 2).Render(s.String()))
	v.WindowTitle = fensterTitel

	return v
}

func (m model) tabelle() string {
	eintraege := azr.Berechne(m.beginn, m.jetzt, m.ziele)
	st := m.styles

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(st.tableBorder).
		Headers("", "Zeitpunkt", "Status").
		Row("Beginn", azr.FormatZeitpunkt(m.beginn), "")

	for _, e := range eintraege {
		status := "noch " + azr.FormatDauer(e.Rest)
		if e.Erreicht {
			status = "erreicht"
		}

		t.Row(e.Name, azr.FormatZeitpunkt(e.Ende), status)
	}

	t.StyleFunc(func(row, col int) lipgloss.Style {
		switch {
		case row == table.HeaderRow:
			return st.tableHeader
		case row > 0 && col == 2 && eintraege[row-1].Erreicht:
			return st.erreicht
		default:
			return st.tableCell
		}
	})

	return t.Render()
}
