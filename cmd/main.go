// Arbeitszeitrechner zeigt im Terminal an, wann nach dem Einchecken der
// Standard-Tag und die maximale Arbeitszeit erreicht sind.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	azr "github.com/muunleit-projects/Arbeitszeitrechner"
)

// version wird beim Release-Build per -ldflags "-X main.version=..." gesetzt.
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Fehler: %v\n\nZum Beenden Enter drücken.", err)
		// Bei Doppelklick unter Windows schließt sich das Fenster sonst sofort.
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')

		os.Exit(1)
	}
}

func run() error {
	standardPfad, _ := azr.DefaultConfigPfad()

	configPfad := flag.String("config", standardPfad, "Pfad zur Konfigurationsdatei")
	zeigeVersion := flag.Bool("version", false, "Version anzeigen")
	flag.Parse()

	if *zeigeVersion {
		fmt.Println(version)

		return nil
	}

	cfg := azr.DefaultConfig()

	if *configPfad != "" {
		var err error
		if cfg, err = azr.LoadConfig(*configPfad); err != nil {
			return err
		}
	}

	_, err := tea.NewProgram(newModel(cfg.Ziele, time.Now, *configPfad)).Run()

	return err
}
