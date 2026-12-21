package arbeitszeitrechner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Dauer ist eine Zeitspanne, die in JSON als "h:mm" geschrieben wird.
type Dauer time.Duration

// MarshalJSON schreibt die Dauer als "h:mm".
func (d Dauer) MarshalJSON() ([]byte, error) {
	minuten := int(time.Duration(d) / time.Minute)

	return json.Marshal(fmt.Sprintf("%d:%02d", minuten/60, minuten%60))
}

// UnmarshalJSON liest eine Dauer im Format "h:mm".
func (d *Dauer) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("ungültige Dauer (erwartet Text \"h:mm\"): %w", err)
	}

	stunden, minuten, ok := strings.Cut(s, ":")
	h, okH := ziffern(stunden)
	m, okM := ziffern(minuten)

	if !ok || !okH || !okM || len(minuten) != 2 || m > 59 {
		return fmt.Errorf("ungültige Dauer %q (erwartet h:mm)", s)
	}

	*d = Dauer(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)

	return nil
}

// Ziel ist eine Arbeitszeit samt Pause, deren Ende angezeigt wird.
type Ziel struct {
	Name        string `json:"name"`
	Arbeitszeit Dauer  `json:"arbeitszeit"`
	Pause       Dauer  `json:"pause"`
}

// Gesamt ist die Anwesenheitszeit: Arbeitszeit plus Pause.
func (z Ziel) Gesamt() time.Duration {
	return time.Duration(z.Arbeitszeit) + time.Duration(z.Pause)
}

// Config enthält die einstellbaren Ziele.
type Config struct {
	Ziele []Ziel `json:"ziele"`
}

// DefaultConfig liefert die Standard-Ziele: 7:48 h Arbeit + 30 min Pause und
// die gesetzliche Höchstarbeitszeit von 10 h + 45 min Pause.
func DefaultConfig() Config {
	return Config{Ziele: []Ziel{
		{
			Name:        "Standard-Tag",
			Arbeitszeit: Dauer(7*time.Hour + 48*time.Minute),
			Pause:       Dauer(30 * time.Minute),
		},
		{
			Name:        "maximale Arbeitszeit",
			Arbeitszeit: Dauer(10 * time.Hour),
			Pause:       Dauer(45 * time.Minute),
		},
	}}
}

// DefaultConfigPfad liefert den Standard-Ort der Konfigurationsdatei, unter
// Windows z. B. %AppData%\Arbeitszeitrechner\config.json.
func DefaultConfigPfad() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "Arbeitszeitrechner", "config.json"), nil
}

// LoadConfig liest die Konfiguration aus pfad. Gibt es die Datei nicht, wird
// sie mit der Standard-Konfiguration angelegt.
func LoadConfig(pfad string) (Config, error) {
	inhalt, err := os.ReadFile(pfad)
	if errors.Is(err, fs.ErrNotExist) {
		cfg := DefaultConfig()

		return cfg, schreibeConfig(pfad, cfg)
	}

	if err != nil {
		return Config{}, err
	}

	var cfg Config

	dec := json.NewDecoder(bytes.NewReader(inhalt))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("ungültige Konfiguration %s: %w", pfad, err)
	}

	if err := cfg.pruefe(); err != nil {
		return Config{}, fmt.Errorf("ungültige Konfiguration %s: %w", pfad, err)
	}

	return cfg, nil
}

func (c Config) pruefe() error {
	if len(c.Ziele) == 0 {
		return errors.New("keine Ziele angegeben")
	}

	for i, z := range c.Ziele {
		if strings.TrimSpace(z.Name) == "" {
			return fmt.Errorf("Ziel %d: Name fehlt", i+1)
		}

		if z.Gesamt() <= 0 {
			return fmt.Errorf("Ziel %q: Arbeitszeit und Pause sind 0", z.Name)
		}
	}

	return nil
}

func schreibeConfig(pfad string, cfg Config) error {
	inhalt, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		return err
	}

	return os.WriteFile(pfad, append(inhalt, '\n'), 0o644)
}
