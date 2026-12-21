// Package arbeitszeitrechner berechnet, wann nach einem Arbeitsbeginn
// bestimmte Arbeitszeit-Ziele (z. B. Standard-Tag, Höchstarbeitszeit)
// erreicht sind und wie viel Zeit bis dahin noch bleibt.
package arbeitszeitrechner

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrUngueltigeUhrzeit wird zurückgegeben, wenn eine Eingabe keine gültige
// Uhrzeit ist.
var ErrUngueltigeUhrzeit = errors.New("ungültige Uhrzeit")

// Uhrzeit ist eine Tageszeit ohne Datum.
type Uhrzeit struct {
	Stunde int
	Minute int
}

// ParseUhrzeit liest eine Uhrzeit. Erlaubt sind "8:12", "08:12", "8.12",
// "8,12", "812", "0812" sowie nur die Stunde, z. B. "8".
func ParseUhrzeit(s string) (Uhrzeit, error) {
	s = strings.TrimSpace(s)
	fehler := fmt.Errorf("%w: %q (erwartet hh:mm)", ErrUngueltigeUhrzeit, s)

	var stunden, minuten string

	if i := strings.IndexAny(s, ":.,"); i >= 0 {
		stunden, minuten = s[:i], s[i+1:]
		if len(stunden) < 1 || len(stunden) > 2 || len(minuten) != 2 {
			return Uhrzeit{}, fehler
		}
	} else {
		switch len(s) {
		case 1, 2:
			stunden, minuten = s, "00"
		case 3, 4:
			stunden, minuten = s[:len(s)-2], s[len(s)-2:]
		default:
			return Uhrzeit{}, fehler
		}
	}

	h, okH := ziffern(stunden)
	m, okM := ziffern(minuten)

	if !okH || !okM || h > 23 || m > 59 {
		return Uhrzeit{}, fehler
	}

	return Uhrzeit{Stunde: h, Minute: m}, nil
}

// ziffern wandelt einen String, der nur aus Ziffern besteht, in eine Zahl um.
func ziffern(s string) (int, bool) {
	if s == "" {
		return 0, false
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}

	n, err := strconv.Atoi(s)

	return n, err == nil
}

// Beginn liefert den Zeitpunkt des Arbeitsbeginns: die Uhrzeit am Tag von
// now. Läge dieser Zeitpunkt in der Zukunft, ist der Vortag gemeint.
func Beginn(now time.Time, u Uhrzeit) time.Time {
	beginn := time.Date(now.Year(), now.Month(), now.Day(),
		u.Stunde, u.Minute, 0, 0, now.Location())

	if beginn.After(now) {
		beginn = beginn.AddDate(0, 0, -1)
	}

	return beginn
}

// Eintrag ist das Ergebnis für ein Ziel.
type Eintrag struct {
	Name     string
	Ende     time.Time     // Zeitpunkt, an dem das Ziel erreicht ist
	Rest     time.Duration // verbleibende Zeit, 0 wenn erreicht
	Erreicht bool
}

// Berechne liefert für jedes Ziel, wann es ausgehend von beginn erreicht
// ist und wie viel Zeit zum Zeitpunkt now noch bleibt.
func Berechne(beginn, now time.Time, ziele []Ziel) []Eintrag {
	eintraege := make([]Eintrag, 0, len(ziele))

	for _, z := range ziele {
		e := Eintrag{Name: z.Name, Ende: beginn.Add(z.Gesamt())}

		if e.Ende.After(now) {
			e.Rest = e.Ende.Sub(now)
		} else {
			e.Erreicht = true
		}

		eintraege = append(eintraege, e)
	}

	return eintraege
}

// FormatDauer formatiert eine Dauer als "h:mm h". Angefangene Minuten werden
// aufgerundet, negative Dauern als "0:00 h" ausgegeben.
func FormatDauer(d time.Duration) string {
	if d < 0 {
		d = 0
	}

	minuten := int((d + time.Minute - 1) / time.Minute)

	return fmt.Sprintf("%d:%02d h", minuten/60, minuten%60)
}

var wochentage = [...]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}

// FormatZeitpunkt formatiert einen Zeitpunkt als "16:30  Do 23.07.2020"
// mit deutschem Wochentag.
func FormatZeitpunkt(t time.Time) string {
	return t.Format("15:04  ") + wochentage[t.Weekday()] + t.Format(" 02.01.2006")
}
