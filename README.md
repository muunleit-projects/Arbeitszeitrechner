# Arbeitszeitrechner

Kleines Terminal-Programm: Du gibst ein, wann du eingecheckt hast, und es zeigt dir,
wann dein Standard-Tag und die maximale Arbeitszeit erreicht sind und wie viel Zeit
bis dahin noch bleibt. Die Restzeit zählt live jede Minute herunter.

```
╭──────────────────────┬──────────────────────┬─────────────╮
│                      │ Zeitpunkt            │ Status      │
├──────────────────────┼──────────────────────┼─────────────┤
│ Beginn               │ 08:12  Do 23.07.2020 │             │
│ Standard-Tag         │ 16:30  Do 23.07.2020 │ erreicht    │
│ maximale Arbeitszeit │ 18:57  Do 23.07.2020 │ noch 2:17 h │
╰──────────────────────┴──────────────────────┴─────────────╯
```

## Download (Windows)

1. Öffne die Seite [**Releases**](https://github.com/muunleit-projects/Arbeitszeitrechner/releases/latest).
2. Lade die passende Datei herunter:
   - `arbeitszeitrechner-windows-amd64.exe`: für fast alle Windows-PCs (Intel/AMD)
   - `arbeitszeitrechner-windows-arm64.exe`: für Windows auf ARM (z. B. Snapdragon-Laptops)
3. Doppelklick auf die `.exe` startet das Programm.

> **Hinweis zu „Der Computer wurde durch Windows geschützt“:**
> Die Datei ist nicht digital signiert, daher warnt Windows SmartScreen beim ersten Start.
> Klicke auf **Weitere Informationen** → **Trotzdem ausführen**.

Am besten sieht das Programm in **Windows Terminal** aus (Standard unter Windows 11).

## Bedienung

Die Uhrzeit kann flexibel eingegeben werden: `8:12`, `08:12`, `8.12`, `8,12`, `812`
oder nur `8` (= 8:00). Liegt die Uhrzeit in der Zukunft, ist der Vortag gemeint
(Nachtschicht).

| Taste   | Funktion                   |
| ------- | -------------------------- |
| `Enter` | Eingabe bestätigen         |
| `r`     | neue Eingabe               |
| `q`     | beenden (in der Anzeige)   |
| `Esc`   | beenden                    |

## Einstellungen

Beim ersten Start wird eine Konfigurationsdatei angelegt. Der Pfad steht unten im
Programm, unter Windows ist das:

```
%AppData%\Arbeitszeitrechner\config.json
```

Standardinhalt:

```json
{
  "ziele": [
    { "name": "Standard-Tag", "arbeitszeit": "7:48", "pause": "0:30" },
    { "name": "maximale Arbeitszeit", "arbeitszeit": "10:00", "pause": "0:45" }
  ]
}
```

Ziele können geändert, gelöscht oder ergänzt werden (z. B. ein Teilzeit-Tag).
Ein anderer Pfad lässt sich mit `arbeitszeitrechner.exe -config pfad\zur\datei.json`
angeben. `-version` zeigt die Version an.

## Entwicklung

Voraussetzung: [Go](https://go.dev/dl/) 1.26 oder neuer.

```sh
make test      # go vet + Tests
make lint      # staticcheck
make run       # Programm starten
make windows   # Windows-.exe-Dateien nach bin/ bauen (ohne Icon)
```

## Neue Version veröffentlichen

```sh
git tag v1.0.0
git push origin v1.0.0
```

GitHub Actions testet den Code (Linux und Windows), baut die `.exe`-Dateien mit Icon
und Versionsinfo und legt sie in einem neuen Release ab. Bei jedem normalen Push
wird ebenfalls getestet und gebaut; die `.exe`-Dateien liegen dann als Artefakt am
jeweiligen Workflow-Lauf.
