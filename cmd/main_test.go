package main

import (
	"image/color"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	azr "github.com/muunleit-projects/Arbeitszeitrechner"
)

// uhr ist eine verstellbare Uhr für Tests.
type uhr struct{ t time.Time }

func (u *uhr) now() time.Time { return u.t }

func neuesTestModel() (model, *uhr) {
	u := &uhr{t: time.Date(2020, 7, 23, 13, 6, 0, 0, time.Local)}
	m := newModel(azr.DefaultConfig().Ziele, u.now, "C:\\cfg\\config.json")

	return m, u
}

func tippe(t *testing.T, m model, text string) model {
	t.Helper()

	for _, r := range text {
		m = update(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}

	return m
}

func taste(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code} }

func update(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()

	next, _ := m.Update(msg)

	return next.(model)
}

func inhalt(m model) string { return ansi.Strip(m.View().Content) }

func TestEingabeZeigtTabelle(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	m = tippe(t, m, "8.12")

	next, cmd := m.Update(taste(tea.KeyEnter))
	m = next.(model)

	if m.state != stateDisplay {
		t.Fatalf("state=%v, want stateDisplay", m.state)
	}

	if cmd == nil {
		t.Error("nach Enter muss ein Tick für den Countdown gestartet werden")
	}

	v := inhalt(m)
	for _, want := range []string{
		"Beginn", "08:12  Do 23.07.2020",
		"Standard-Tag", "16:30  Do 23.07.2020", "noch 3:24 h",
		"maximale Arbeitszeit", "18:57  Do 23.07.2020", "noch 5:51 h",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("Ansicht enthält %q nicht:\n%s", want, v)
		}
	}
}

func TestUngueltigeEingabeZeigtFehler(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	m = tippe(t, m, "25:00")
	m = update(t, m, taste(tea.KeyEnter))

	if m.state != stateInput {
		t.Fatalf("state=%v, want stateInput", m.state)
	}

	if v := inhalt(m); !strings.Contains(v, "Fehler") || !strings.Contains(v, "ungültige Uhrzeit") {
		t.Errorf("Fehlermeldung fehlt:\n%s", v)
	}
}

func TestTickAktualisiertRestzeit(t *testing.T) {
	t.Parallel()

	m, u := neuesTestModel()
	m = tippe(t, m, "8:12")
	m = update(t, m, taste(tea.KeyEnter))

	u.t = time.Date(2020, 7, 23, 16, 31, 0, 0, time.Local)

	next, cmd := m.Update(tickMsg{gen: m.gen, t: u.t})
	m = next.(model)

	if cmd == nil {
		t.Error("nach einem Tick muss der nächste geplant werden")
	}

	v := inhalt(m)
	if !strings.Contains(v, "erreicht") {
		t.Errorf("Standard-Tag sollte erreicht sein:\n%s", v)
	}

	if !strings.Contains(v, "noch 2:26 h") {
		t.Errorf("Restzeit maximale Arbeitszeit sollte 2:26 h sein:\n%s", v)
	}
}

func TestAlterTickWirdIgnoriert(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	m = tippe(t, m, "8:12")
	m = update(t, m, taste(tea.KeyEnter))
	alteGen := m.gen

	m = update(t, m, tea.KeyPressMsg{Code: 'r', Text: "r"})
	m = tippe(t, m, "9:00")
	m = update(t, m, taste(tea.KeyEnter))

	if _, cmd := m.Update(tickMsg{gen: alteGen, t: time.Now()}); cmd != nil {
		t.Error("Tick einer alten Berechnung darf keinen neuen Tick starten")
	}
}

func TestNeustartNutztAktuelleUhrzeit(t *testing.T) {
	t.Parallel()

	m, u := neuesTestModel()
	m = tippe(t, m, "8:12")
	m = update(t, m, taste(tea.KeyEnter))
	m = update(t, m, tea.KeyPressMsg{Code: 'r', Text: "r"})

	if m.state != stateInput {
		t.Fatalf("state=%v, want stateInput", m.state)
	}

	u.t = time.Date(2020, 7, 23, 14, 0, 0, 0, time.Local)
	m = tippe(t, m, "8:12")
	m = update(t, m, taste(tea.KeyEnter))

	if v := inhalt(m); !strings.Contains(v, "noch 2:30 h") {
		t.Errorf("Restzeit sollte mit aktueller Uhrzeit (14:00) berechnet sein:\n%s", v)
	}
}

func TestBeenden(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()

	for _, tt := range []struct {
		name  string
		setup func(model) model
		msg   tea.KeyPressMsg
	}{
		{"Esc in Eingabe", func(m model) model { return m }, taste(tea.KeyEscape)},
		{"Strg+C", func(m model) model { return m }, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
		{"q in Anzeige", func(m model) model {
			return update(t, tippe(t, m, "8:00"), taste(tea.KeyEnter))
		}, tea.KeyPressMsg{Code: 'q', Text: "q"}},
	} {
		_, cmd := tt.setup(m).Update(tt.msg)
		if cmd == nil {
			t.Errorf("%s: kein Befehl", tt.name)

			continue
		}

		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%s: Befehl ist kein Quit", tt.name)
		}
	}
}

func TestQInEingabeIstText(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	m = tippe(t, m, "q")

	if m.textInput.Value() != "q" {
		t.Errorf("Eingabe=%q, want \"q\"", m.textInput.Value())
	}
}

func TestViewMetadaten(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	v := m.View()

	if v.WindowTitle != "Arbeitszeitrechner" {
		t.Errorf("WindowTitle=%q", v.WindowTitle)
	}

	text := ansi.Strip(v.Content)
	if !strings.Contains(text, version) {
		t.Errorf("Version %q fehlt:\n%s", version, text)
	}

	if !strings.Contains(text, "C:\\cfg\\config.json") {
		t.Errorf("Pfad der Konfiguration fehlt:\n%s", text)
	}
}

func TestHellerHintergrund(t *testing.T) {
	t.Parallel()

	m, _ := neuesTestModel()
	if !m.isDark {
		t.Fatal("Standard sollte dunkler Hintergrund sein")
	}

	m = update(t, m, tea.BackgroundColorMsg{Color: color.White})
	if m.isDark {
		t.Error("nach weißem Hintergrund sollte isDark=false sein")
	}
}
