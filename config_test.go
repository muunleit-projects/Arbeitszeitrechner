package arbeitszeitrechner_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	azr "github.com/muunleit-projects/Arbeitszeitrechner"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	ziele := azr.DefaultConfig().Ziele
	if len(ziele) != 2 {
		t.Fatalf("len(Ziele)=%d, want 2", len(ziele))
	}

	for _, tt := range []struct {
		ziel   azr.Ziel
		name   string
		gesamt time.Duration
	}{
		{ziele[0], "Standard-Tag", 8*time.Hour + 18*time.Minute},
		{ziele[1], "maximale Arbeitszeit", 10*time.Hour + 45*time.Minute},
	} {
		if tt.ziel.Name != tt.name {
			t.Errorf("Name=%q, want %q", tt.ziel.Name, tt.name)
		}

		if got := tt.ziel.Gesamt(); got != tt.gesamt {
			t.Errorf("%s: Gesamt=%v, want %v", tt.name, got, tt.gesamt)
		}
	}
}

func TestDauerJSON(t *testing.T) {
	t.Parallel()

	d := azr.Dauer(7*time.Hour + 48*time.Minute)

	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := string(b), `"7:48"`; got != want {
		t.Errorf("Marshal=%s, want %s", got, want)
	}

	var back azr.Dauer
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}

	if back != d {
		t.Errorf("Unmarshal=%v, want %v", time.Duration(back), time.Duration(d))
	}
}

func TestDauerJSONFehler(t *testing.T) {
	t.Parallel()

	for _, in := range []string{`"abc"`, `"7"`, `"7:5"`, `"7:60"`, `"-1:00"`, `480`} {
		var d azr.Dauer
		if err := json.Unmarshal([]byte(in), &d); err == nil {
			t.Errorf("Unmarshal(%s) ohne Fehler, Ergebnis %v", in, time.Duration(d))
		}
	}
}

func TestLoadConfigLegtStandardDateiAn(t *testing.T) {
	t.Parallel()

	pfad := filepath.Join(t.TempDir(), "unterordner", "config.json")

	cfg, err := azr.LoadConfig(pfad)
	if err != nil {
		t.Fatalf("LoadConfig err=%v", err)
	}

	if len(cfg.Ziele) != len(azr.DefaultConfig().Ziele) {
		t.Errorf("Ziele=%+v, want Standard", cfg.Ziele)
	}

	inhalt, err := os.ReadFile(pfad)
	if err != nil {
		t.Fatalf("Standard-Datei wurde nicht angelegt: %v", err)
	}

	if !strings.Contains(string(inhalt), `"arbeitszeit": "7:48"`) {
		t.Errorf("Datei-Inhalt unerwartet:\n%s", inhalt)
	}
}

func TestLoadConfigLiestDatei(t *testing.T) {
	t.Parallel()

	pfad := filepath.Join(t.TempDir(), "config.json")
	inhalt := `{"ziele": [{"name": "Teilzeit", "arbeitszeit": "4:00", "pause": "0:00"}]}`

	if err := os.WriteFile(pfad, []byte(inhalt), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := azr.LoadConfig(pfad)
	if err != nil {
		t.Fatalf("LoadConfig err=%v", err)
	}

	if len(cfg.Ziele) != 1 || cfg.Ziele[0].Name != "Teilzeit" || cfg.Ziele[0].Gesamt() != 4*time.Hour {
		t.Errorf("Ziele=%+v", cfg.Ziele)
	}
}

func TestLoadConfigFehler(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name   string
		inhalt string
	}{
		{"kaputtes JSON", `{"ziele": [`},
		{"keine Ziele", `{"ziele": []}`},
		{"Name fehlt", `{"ziele": [{"name": "", "arbeitszeit": "4:00", "pause": "0:00"}]}`},
		{"Dauer null", `{"ziele": [{"name": "x", "arbeitszeit": "0:00", "pause": "0:00"}]}`},
		{"unbekanntes Feld", `{"ziele": [{"name": "x", "arbeitzeit": "4:00"}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pfad := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(pfad, []byte(tt.inhalt), 0o600); err != nil {
				t.Fatal(err)
			}

			if _, err := azr.LoadConfig(pfad); err == nil {
				t.Error("LoadConfig ohne Fehler")
			}
		})
	}
}

func TestDefaultConfigPfad(t *testing.T) {
	t.Parallel()

	pfad, err := azr.DefaultConfigPfad()
	if err != nil {
		t.Skipf("kein Benutzer-Konfigurationsordner: %v", err)
	}

	if filepath.Base(pfad) != "config.json" ||
		filepath.Base(filepath.Dir(pfad)) != "Arbeitszeitrechner" {
		t.Errorf("DefaultConfigPfad=%q", pfad)
	}
}
