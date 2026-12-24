# ADR-0165: Das Wanduhr-Verbot prüft a-check; Use Cases dürfen `time` für Dauern importieren

**Status:** Accepted — Supersedes [`ADR-0040`](0040-clockport.md) (nur die Zeile
der §Fitness Function, und dort nur der Teil zu
`internal/application/usecase/*`; §Entscheidung und das Import-Verbot für
`internal/domain` bleiben in Kraft) · Supersedes
[`ADR-0041`](0041-a-check-maschinenform-architekturpruefung.md) (nur die
Aussagen zur `time`-Regel: das Contra „nicht ausdrückbar“ an Option C, der
Satz „bleibt … Review-Prüfpflicht“ in §Konsequenzen und der
Re-Evaluierungs-Trigger; der Rest bleibt in Kraft)

**Datum:** 2026-12-24

**Autor:** pt9912 (Architect-Rolle, Modul 8)

**Bezug:** [`ADR-0040`](0040-clockport.md) ·
[`ADR-0041`](0041-a-check-maschinenform-architekturpruefung.md) ·
[`ADR-0068`](0068-wegwerf-clients-begrenzte-import-berechtigung.md) (eine
erweiterte Regel in `.a-check.yml` braucht eine ADR) ·
[`ADR-0149`](0149-otlp-metrik-export-mechanismus.md) (Use Case
`exportmetrics`) · [`LH-FA-RET-003`](../../../spec/lastenheft.md) (zeitbasierte
Retention)

**Schärft:** [`ARC-004`](../../../spec/architecture.md) (Zeit als Fähigkeit
hinter einem Outbound Port, wie `ADR-0040`)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md`
§Ziel-Form: ADR (MADR).

---

## Kontext

`ADR-0040` entscheidet: Domain- und Application-Code rufen `time.Now()` nicht
direkt auf. Ihre Fitness-Zeile ist strenger und verbietet den **Import** von
`time` in `internal/domain` und `internal/application/usecase/*`. `ADR-0041`
hält diese Zeile für nicht maschinell prüfbar und überlässt sie dem Review.

Beides passt nicht zum Bestand (gemessen an `03a173d4`):

- `internal/application/usecase/exportmetrics/service.go` importiert `time` für
  `time.Duration` und `5 * time.Minute`; die Uhr liest es über den `ClockPort`.
  Zwei Testdateien (`exportmetrics/service_test.go`, `capture/service_test.go`)
  importieren `time` für `time.After` als Hänger-Schutz. Kein Aufruf von
  `time.Now`, `time.Since` oder `time.Until` steht unter `internal/domain` oder
  `internal/application` (`grep`). Die Entscheidung ist also eingehalten, die
  Fitness-Zeile verletzt.
- Die vier Review- und Verifikations-Berichte zum OTLP-Export nennen den Import
  nicht (`grep` nach `0040`, `"time"`, Wanduhr, Clock: kein Treffer). Die
  Review-Prüfpflicht hat an dieser Stelle nicht gegriffen.
- a-check kann den Import melden: über `tech` mit `^time$` (v0.23.2 und v0.26.0,
  je dieselben drei Befunde im Bestand). `forbidden_constructs` wertet v0.26.0
  an jeder Schicht aus und kann damit auch den **Aufruf** je Schicht verbieten.

## Entscheidung

1. **Use Cases dürfen `time` importieren, die Wanduhr lesen dürfen sie nicht.**
   In `internal/application/**`, Tests eingeschlossen, sind `time.Now`,
   `time.Since` und `time.Until` verboten; Dauern, Fristen und Timer sind
   erlaubt. `internal/domain/**` importiert `time` weiterhin gar nicht.
2. **a-check prüft das.** `.a-check.yml` bekommt:

   ```yaml
   forbidden_constructs:
     domain: ['"time"']
     ports: ["time.Now", "time.Since", "time.Until"]
     app: ["time.Now", "time.Since", "time.Until"]
   ```

3. **Der Re-Evaluierungs-Trigger von `ADR-0041` entfällt.** Ein ergänzendes
   Import-Linting neben a-check wird nicht gebraucht.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun, Review-Prüfpflicht | kein Aufwand | die Fitness-Zeile bleibt verletzt; die Prüfpflicht hat `exportmetrics` nicht gemeldet |
| B — Import-Verbot in Domain und Use Cases über `forbidden_constructs` | eine Regel für beide Schichten; trifft auch Alias-Importe | verlangt den Umbau von drei Dateien ohne Gewinn an Testbarkeit: `time.Duration` liest keine Uhr |
| C — Import-Verbot über `tech` mit `^time$` | prüft das Import-Symbol statt Text | unterscheidet Import und Aufruf nicht (Contra wie B); wirkt auf jede Schicht außerhalb seiner Zonen, die Zonen müssen also jeden erlaubten Baum aufzählen |
| **D — Aufruf-Verbot in Ports und Use Cases, Import-Verbot in der Domain (gewählt)** | prüft, was `ADR-0040` entscheidet; Bestand grün ohne Code-Änderung; vier Zeilen Konfiguration, ein Mechanismus | Textmuster: siehe Grenzen in §Konsequenzen |

## Konsequenzen

- Positiv: Der Bestand entspricht der Regel, und ein direkter Uhr-Aufruf macht
  `make gates` rot.
- Negativ, akzeptiert: Das Muster ist Text. Ungemeldet bleiben ein Aufruf über
  einen Alias (`import t "time"`, dann `t.Now()`) in Ports oder Use Cases und ein
  Import in Rohstring-Form in der Domain; beides sieht das Review. Umgekehrt wird
  ein Zeichenketten-Literal `"time"` in der Domain ohne Import gemeldet; im
  Bestand gibt es keines (Lauf mit null Befunden).
- Negativ, akzeptiert: Ein a-check vor v0.25.0 lehnt die Konfiguration ab
  (gemessen mit v0.23.2: Exit 2; die Versionsgrenze nach dem Changelog). Ein
  Rückschritt des Pins nimmt den Block mit zurück.
- Folgepflicht: ein eigener Slice trägt den Block in `.a-check.yml` ein und
  zieht `harness/sensors/a-check.md` nach.

## Fitness Function (falls maschinell prüfbar)

Gemessen mit a-check v0.26.0 (`dee4e097…`) auf Kopien von `03a173d4` mit dem
Block aus Entscheidung 2; die Mutationen sind eingebaute Go-Dateien.

| Tooling | Regel | Make-Target |
|---|---|---|
| a-check `forbidden_constructs` | **Gemessen:** Bestand `gesamt: 0 Befund(e)`, Exit 0 | `make a-check` |
| a-check `forbidden_constructs` | **Gemessen**, je in `internal/domain/model`, `internal/application/port/outbound` und `internal/application/usecase/capture`: `time.Now`, `time.Since`, `time.Until` je ein Befund in Port (`port-impurity`) und Use Case (`forbidden-construct`); der Import in der Domain ein Befund je Datei, auch mit Alias; Exit 1. In den übrigen Paketen der drei Schichten: *hergeleitet* aus den Globs | `make a-check` |
| a-check `forbidden_constructs` | **Gemessen**, kein Befund: `time.Now()` nur im Kommentar und `t.Now()` über einen Alias im Use Case; ein Rohstring-Import von `time` in der Domain. **Gemessen**, ein Befund: `const zz = "time"` ohne Import in der Domain | `make a-check` |

## Re-Evaluierungs-Trigger

- Ein Wanduhr-Aufruf in Ports oder Use Cases kommt an `make a-check` vorbei in
  den Hauptzweig (Alias oder anderer Weg). Dann das Import-Verbot (Option B oder
  C) neu abwägen.

Andernfalls permanent.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-24 | Accepted | Architect-Zug zu `slice-gate-werkzeug-acheck-v0-26-0` |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
