package arbeitszeitrechner_test

import (
	"errors"
	"testing"
	"time"

	azr "github.com/muunleit-projects/Arbeitszeitrechner"
)

// jetzt ist der feste "aktuelle" Zeitpunkt aller Tests: Do 23.07.2020 13:06.
var jetzt = time.Date(2020, 7, 23, 13, 6, 0, 0, time.Local)

func TestParseUhrzeit(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		eingabe string
		want    azr.Uhrzeit
	}{
		{"8:12", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"08:12", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"8.12", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"8,12", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"812", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"0812", azr.Uhrzeit{Stunde: 8, Minute: 12}},
		{"2205", azr.Uhrzeit{Stunde: 22, Minute: 5}},
		{"8", azr.Uhrzeit{Stunde: 8, Minute: 0}},
		{"17", azr.Uhrzeit{Stunde: 17, Minute: 0}},
		{"0:00", azr.Uhrzeit{Stunde: 0, Minute: 0}},
		{"23:59", azr.Uhrzeit{Stunde: 23, Minute: 59}},
		{"  7:30 ", azr.Uhrzeit{Stunde: 7, Minute: 30}},
	} {
		t.Run(tt.eingabe, func(t *testing.T) {
			t.Parallel()

			got, err := azr.ParseUhrzeit(tt.eingabe)
			if err != nil {
				t.Fatalf("ParseUhrzeit(%q) err=%v", tt.eingabe, err)
			}

			if got != tt.want {
				t.Errorf("ParseUhrzeit(%q)=%+v, want %+v", tt.eingabe, got, tt.want)
			}
		})
	}
}

func TestParseUhrzeitFehler(t *testing.T) {
	t.Parallel()

	for _, eingabe := range []string{
		"", "   ", "abc", "25:00", "24:00", "8:60", "8:5", "12345", "8:12:00",
		"-1:00", "8:", ":30", "8.1a", "960",
	} {
		t.Run(eingabe, func(t *testing.T) {
			t.Parallel()

			_, err := azr.ParseUhrzeit(eingabe)
			if !errors.Is(err, azr.ErrUngueltigeUhrzeit) {
				t.Errorf("ParseUhrzeit(%q) err=%v, want ErrUngueltigeUhrzeit", eingabe, err)
			}
		})
	}
}

func TestBeginn(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		uhrzeit azr.Uhrzeit
		want    time.Time
	}{
		{"heute", azr.Uhrzeit{Stunde: 8, Minute: 12},
			time.Date(2020, 7, 23, 8, 12, 0, 0, time.Local)},
		{"genau jetzt", azr.Uhrzeit{Stunde: 13, Minute: 6},
			time.Date(2020, 7, 23, 13, 6, 0, 0, time.Local)},
		{"in der Zukunft wird gestern", azr.Uhrzeit{Stunde: 22, Minute: 12},
			time.Date(2020, 7, 22, 22, 12, 0, 0, time.Local)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := azr.Beginn(jetzt, tt.uhrzeit); !got.Equal(tt.want) {
				t.Errorf("Beginn=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestBeginnNutztZeitzoneVonJetzt(t *testing.T) {
	t.Parallel()

	berlin := time.FixedZone("Test", 2*60*60)
	now := time.Date(2020, 7, 23, 13, 6, 0, 0, berlin)

	got := azr.Beginn(now, azr.Uhrzeit{Stunde: 8, Minute: 0})
	if got.Location() != berlin {
		t.Errorf("Location=%v, want %v", got.Location(), berlin)
	}
}

func TestBerechne(t *testing.T) {
	t.Parallel()

	ziele := azr.DefaultConfig().Ziele

	for _, tt := range []struct {
		name   string
		beginn time.Time
		want   []azr.Eintrag
	}{
		{
			name:   "Standardfall",
			beginn: time.Date(2020, 7, 23, 8, 12, 0, 0, time.Local),
			want: []azr.Eintrag{
				{Name: "Standard-Tag", Ende: time.Date(2020, 7, 23, 16, 30, 0, 0, time.Local),
					Rest: 3*time.Hour + 24*time.Minute},
				{Name: "maximale Arbeitszeit", Ende: time.Date(2020, 7, 23, 18, 57, 0, 0, time.Local),
					Rest: 5*time.Hour + 51*time.Minute},
			},
		},
		{
			name:   "Nachtschicht, alles erreicht",
			beginn: time.Date(2020, 7, 22, 22, 12, 0, 0, time.Local),
			want: []azr.Eintrag{
				{Name: "Standard-Tag", Ende: time.Date(2020, 7, 23, 6, 30, 0, 0, time.Local),
					Erreicht: true},
				{Name: "maximale Arbeitszeit", Ende: time.Date(2020, 7, 23, 8, 57, 0, 0, time.Local),
					Erreicht: true},
			},
		},
		{
			name:   "Ende genau jetzt gilt als erreicht",
			beginn: time.Date(2020, 7, 23, 4, 48, 0, 0, time.Local),
			want: []azr.Eintrag{
				{Name: "Standard-Tag", Ende: jetzt, Erreicht: true},
				{Name: "maximale Arbeitszeit", Ende: time.Date(2020, 7, 23, 15, 33, 0, 0, time.Local),
					Rest: 2*time.Hour + 27*time.Minute},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := azr.Berechne(tt.beginn, jetzt, ziele)
			if len(got) != len(tt.want) {
				t.Fatalf("len=%d, want %d: %+v", len(got), len(tt.want), got)
			}

			for i := range got {
				g, w := got[i], tt.want[i]
				if g.Name != w.Name || !g.Ende.Equal(w.Ende) || g.Rest != w.Rest || g.Erreicht != w.Erreicht {
					t.Errorf("Eintrag %d:\n got=%+v\nwant=%+v", i, g, w)
				}
			}
		})
	}
}

func TestFormatDauer(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		dauer time.Duration
		want  string
	}{
		{3*time.Hour + 24*time.Minute, "3:24 h"},
		{5 * time.Minute, "0:05 h"},
		{12 * time.Hour, "12:00 h"},
		// angefangene Minuten zählen voll, damit nie "0:00 h" vor dem Ziel steht
		{30 * time.Second, "0:01 h"},
		{time.Hour + 59*time.Minute + time.Second, "2:00 h"},
		{0, "0:00 h"},
		{-time.Hour, "0:00 h"},
	} {
		if got := azr.FormatDauer(tt.dauer); got != tt.want {
			t.Errorf("FormatDauer(%v)=%q, want %q", tt.dauer, got, tt.want)
		}
	}
}

func TestFormatZeitpunkt(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		t    time.Time
		want string
	}{
		{time.Date(2020, 7, 20, 8, 12, 0, 0, time.Local), "08:12  Mo 20.07.2020"},
		{time.Date(2020, 7, 21, 8, 12, 0, 0, time.Local), "08:12  Di 21.07.2020"},
		{time.Date(2020, 7, 22, 8, 12, 0, 0, time.Local), "08:12  Mi 22.07.2020"},
		{time.Date(2020, 7, 23, 16, 30, 0, 0, time.Local), "16:30  Do 23.07.2020"},
		{time.Date(2020, 7, 24, 8, 12, 0, 0, time.Local), "08:12  Fr 24.07.2020"},
		{time.Date(2020, 7, 25, 8, 12, 0, 0, time.Local), "08:12  Sa 25.07.2020"},
		{time.Date(2020, 7, 26, 8, 12, 0, 0, time.Local), "08:12  So 26.07.2020"},
	} {
		if got := azr.FormatZeitpunkt(tt.t); got != tt.want {
			t.Errorf("FormatZeitpunkt(%v)=%q, want %q", tt.t, got, tt.want)
		}
	}
}
