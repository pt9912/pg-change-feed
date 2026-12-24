# Architect-Verdikt — a-check v0.26.0: `time`-Regel und Regelnamen im Vertrag

**Datum:** 2026-12-24 · **Stand:** `03a173d4` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:**
`slice-gate-werkzeug-acheck-v0-26-0` §7 „Gemeldet, nicht geändert“ und F-1 bis F-3
aus `review-slice-gate-werkzeug-acheck-v0-26-0` (Commit `e3e51bd4`).

**Bezug:** [`ADR-0040`](../plan/adr/0040-clockport.md) ·
[`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md) ·
[`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) ·
[`harness/sensors/a-check.md`](../../harness/sensors/a-check.md).

Alle Messungen: a-check v0.26.0 (`dee4e097…`) auf Kopien von `03a173d4`, Aufruf
wie in `a-check.mk`; „beide Stände“ heißt zusätzlich v0.23.2 (`2368f7b3…`).
Quelltext und Handbuch am Tag `v0.26.0` gelesen.

## 1. Trigger von ADR-0041 und Aktivierung

**Verdikt: Der Trigger ist nicht eingetreten, sondern gegenstandslos. Die Regel
wird aktiviert, als Aufruf-Verbot, per `ADR-0165`.** Der Trigger setzt voraus,
dass a-check die Regel nicht ausdrücken kann, und verlangt dann ein zweites
Werkzeug. Die Voraussetzung stimmt nicht, auch nicht für v0.23.2: `tech` mit
`^time$` meldet in beiden Ständen dieselben drei Importe im Bestand (F-1
bestätigt; der vierte Befund dort kam aus der eingebauten Datei).

`forbidden_constructs` ist trotzdem der Weg. Nur dieser Schlüssel trennt Aufruf und
Import und gilt je Schicht. `tech` verbietet den ganzen Import und wirkt auf jede
Schicht außerhalb seiner Zonen. Der Preis ist die Textprüfung: `const zz = "time"`
ohne Import wird in der Domain gemeldet (bestätigt). Im Bestand kommt das nicht
vor, das ist ein akzeptiertes Negativ.

Der Nutzen: Die Review-Prüfpflicht hat den Import in `exportmetrics` nicht
gemeldet (kein Treffer in den vier Berichten zum OTLP-Export). Die Kosten sind
vier Zeilen Konfiguration; der Bestand bleibt bei null Befunden.

## 2. Bestand gegen ADR-0040

**Verdikt: §Entscheidung ist eingehalten, die Fitness-Zeile ist verletzt.**

| Datei | Gebrauch von `time` | Liest die Wanduhr? |
|---|---|---|
| `internal/application/usecase/exportmetrics/service.go` | `time.Duration`, `5 * time.Minute` | nein, `s.clock.Now()` |
| `internal/application/usecase/exportmetrics/service_test.go` | `time.After` als Hänger-Schutz | nein |
| `internal/application/usecase/capture/service_test.go` | `time.After` als Hänger-Schutz (zwei Stellen) | nein |

Die Entscheidung verbietet den Aufruf von `time.Now()`, die Fitness-Zeile den
Import. Der Wortlaut der Zeile deckt den Bestand nicht. Ein Umbau brächte nichts,
weil eine Dauer keine Uhr liest. `ADR-0165` löst deshalb den Use-Case-Teil der
Zeile ab. Für `internal/domain` bleibt das Import-Verbot; dort ist es eingehalten.
Kein Code ändert sich.

## 3. Regelnamen und Reichweite im Vertrag

**Verdikt: Der Implementer hat recht. Der Vertrag wird berichtigt, die
Konfiguration bleibt.**

- `core-impurity` verlangt die Rolle `domain`. a-check leitet sie nur aus dem
  Schichtnamen `core` ab (`InferRole`); die Schicht heißt hier `domain` und trägt
  keine `role`.
- `tech-leak` und `construct-leak` verlangen `tech` bzw. `constructs`; beide
  fehlen.
- Probe (Domain importiert Port, Adapter und `pgx`; Port und Use Case importieren
  Adapter und `pgx`): vier Befunde, zweimal `wrong-direction`, je einmal
  `port-impurity` und `app-impurity`. **Kein `pgx`-Import wird gemeldet.**

Mit `role: domain` meldet dieselbe Probe dieselben vier Stellen; nur der Name
wechselt zu `core-impurity`. Das lohnt keine Änderung. Eine `tech`-Liste wäre eine
neue Regel ohne belegten Verstoß und bleibt aus.

**F-3, Adapter derselben Seite: Vertrag präzisieren.** `driving/http` →
`driving/grpc` und `driven/natsstream` → `driven/natsnotify` bleiben ungemeldet.
Zwei Globs statt einem (`internal/adapters/driving/**`,
`internal/adapters/driven/**`) würden beide melden, bei null Befunden im Bestand
(gemessen). Die Sicht (`spec/architecture.md` §2) verbietet solche Importe aber
nicht, und keiner kommt vor. Das wäre eine neue Architekturregel ohne Anlass. Tritt
ein Fall auf, ist die Zeile bekannt und braucht eine ADR.

**F-2, Importformen: ein Satz in §Grenze genügt.** Beide Stände übersehen einen
Import in Rohstring-Form und einen Import hinter `;` im Block (gemessen, auch im
einzeiligen Block). Im Go-Code des Repos kommt keine der Formen vor (`git grep`).

Ebenfalls ungemeldet und nur zu benennen: ein Driven Adapter, der einen Inbound
Port importiert (`driven/systemclock` → `port/inbound`), und ein Import von
`internal/bootstrap` (`driving/http` → `internal/bootstrap`).

## 4. Vorgaben

**An den laufenden Slice** `slice-gate-werkzeug-acheck-v0-26-0`: keine Änderung an
Pin, `.a-check.yml` oder Vertrag. In §7 nennt der Planner bei der Closure dieses
Verdikt, `ADR-0165` und den Folge-Slice, und ergänzt am Punkt „`time`-Regel“:

```text
Den Import melden beide Stände schon über `tech` mit `^time$`; neu ist, dass
`forbidden_constructs` den Aufruf je Schicht verbieten kann.
```

**Ein eigener Slice** (Vorschlag: `slice-acheck-wanduhr-verbot`), vor
`slice-spec-festlegungen-code-gates`, weil dieser den Vertrag misst. Drei Dateien,
kein Go-Code:

1. `.a-check.yml`, vor dem Kommentar zu `composition_root`:

   ```yaml
   # Wanduhr (`ADR-0165`): Ports und Use Cases lesen die Zeit über den
   # `ClockPort`, die Domain importiert `time` nicht. Die Muster sind Text: ein
   # Alias-Import (`import t "time"`) in Ports oder Use Cases bleibt ungemeldet.
   forbidden_constructs:
     domain: ['"time"']
     ports: ["time.Now", "time.Since", "time.Until"]
     app: ["time.Now", "time.Since", "time.Until"]
   ```

2. `harness/sensors/a-check.md` §Vertrag, der Teil ab „Abhängigkeiten zeigen nach
   innen“, wird ersetzt durch:

   ```text
   Abhängigkeiten zeigen nach innen (`wrong-direction`, `app-impurity`,
   `port-impurity`), Driving und Driven Adapter importieren einander nicht
   (`lateral-adapter`), und Domain, Ports und Use Cases lesen die Wanduhr nicht
   direkt (`forbidden-construct`, in Ports `port-impurity`; `ADR-0165`).
   Dateien unter `composition_root` sind von diesen Regeln ausgenommen.
   ```

   §Grenze Punkt 3 wird ersetzt durch:

   ```text
   3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
      eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
      Cases; Importe zwischen Adaptern derselben Seite; ein Driven Adapter, der
      einen Inbound Port importiert; ein Import von `internal/bootstrap`; ein
      Wanduhr-Aufruf über einen Alias von `time` in Ports oder Use Cases; ein
      Import in Rohstring-Form oder hinter `;` im Import-Block. Diese Fälle
      bleiben Review-Prüfpflicht. Umgekehrt meldet das Wanduhr-Verbot in der
      Domain auch ein Zeichenketten-Literal `"time"` ohne Import.
   ```

   §Bindung nennt zusätzlich `ADR-0165` als Link; im Text des Vertrags wird
   `ADR-0165` ebenfalls verlinkt.

3. `harness/README.md` §Sensors, Zeile `make a-check`: Vertrag „prüft die
   Hexagon-Schichten-Edges und das Wanduhr-Verbot aus `.a-check.yml` gegen den
   Go-Baum — netzlos, read-only, digest-gepinntes Release-Image“; Bindung
   zusätzlich `ADR-0165` als Link.

**DoD des Slice:** `make a-check` am Bestand Exit 0 mit `gesamt: 0 Befund(e)`; auf
einer Kopie im Scratchpad wird je ein Verstoß in Domain, Ports und Use Case rot
gesehen; `make gates` Exit 0.
