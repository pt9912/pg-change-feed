# Verifikation slice-acheck-wanduhr-verbot

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-24 · **Stand:** `039eedda`, Diff `6acbb357..039eedda` (7 Commits), nicht gepusht.
**Gegenstand:** Slice-Plan `slice-acheck-wanduhr-verbot` gegen seine DoD, [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) und den Diff; besonders die Fixrunde `c67bc535` und `039eedda`, die kein Re-Review hatte.
**Eingang:** Belege des Implementers (Plan §3, §7); Review [`review-slice-acheck-wanduhr-verbot.md`](review-slice-acheck-wanduhr-verbot.md) (F-1 LOW, F-2 bis F-4 INFO).
**Bezug:** [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md), [`ADR-0040`](../plan/adr/0040-clockport.md), [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md); keine `LH-*`-ID berührt (Harness-Werkzeug).

## Verdikt: BESTANDEN

Beide Liefer-Punkte sind erfüllt, die Fixrunde hält. Dem Push steht aus Sicht der Verifikation nichts entgegen, sofern `make gates` am letzten Commit dieses Laufs grün ist. Offen sind der Lauf `ci` nach dem Push und die Closure des Planners.

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg |
|---|---|---|
| Liefer-Punkt 1: Regel | erfüllt | Block und Kommentar in `.a-check.yml` gleich dem Block aus Plan §3 (`cmp` Exit 0). `make a-check` Exit 0, `gesamt: 0 Befund(e)`. Je ein Verstoß in Domain, Ports und Use Case rot mit der Regel, grün ohne sie (2.) |
| Liefer-Punkt 2: Vertrag und Index | erfüllt | §Vertrag, §Bindung und die Index-Zeile tragen die Texte aus §3, `ADR-0165` je als Link. §Grenze Punkt 3 ist wortgleich mit dem Verdikt (3.) |
| `make gates` Exit 0 | erfüllt | Lauf des Implementers übernommen aus dem Plan; der eigene Lauf am letzten Commit steht in der Rückmeldung, weil er danach läuft |
| Ausgang für `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open` | sachlich erfüllt, Haken fehlt | `state.md`: verkörpert, Zielort `AGENTS.md` §4 mit Anker `seit slice-acheck-wanduhr-verbot`; Verdikt `architect-verdict-messwerkzeug-grenze-unbenannt-fail-open`; Zähler 3× gleich drei Dateien in `evidence/`. Den Haken setzt laut Verdikt der Planner |
| Review durchgeführt | erfüllt | Report in `1b632fe1`; die Zahlen im Plan (0/0/1/3) stimmen. F-1 und F-2 sind durch die Schlussfassung beantwortet |
| Closure-Notiz, Register, Risiko-Ausgang, Paarungen | noch offen | Planner-Arbeit |

## 2. Bewusstes Brechen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort (`--network none`, read-only), je Fall eine eigene Kopie im Scratchpad: `go.mod`, `.a-check.yml`, `internal`, `cmd`, `test/integration`, `gen`, `tools`, `examples` aus `git archive 039eedda`. 82 Läufe, Exit-Codes direkt gelesen. „Ohne Regel“ ist dieselbe Datei ohne den Block `forbidden_constructs`, sonst gleich (`diff`).

**Rot mit, grün ohne die Regel:**

| Eingebaut | Ort | mit Regel | ohne Regel |
|---|---|---|---|
| nichts | — | 0 Befunde, Exit 0 | 0 Befunde, Exit 0 |
| `import "time"` | `domain/model` | 1 `forbidden-construct`, Exit 1 | 0 Befunde, Exit 0 |
| `time.Now()`, `time.Since(a)`, `time.Until(a)` | `port/outbound`, `port/inbound` | je 3 `port-impurity`, Exit 1 | je 0 Befunde, Exit 0 |
| dieselben Aufrufe | `usecase/capture`, `usecase/exportmetrics` | je 3 `forbidden-construct`, Exit 1 | je 0 Befunde, Exit 0 |

**Aussagen von §Grenze Punkt 3**, mit Regel. „Vier Pakete“ sind die vier Port- und Use-Case-Pakete der Tabelle oben; „drei Schichten“ sind `domain/model`, `port/outbound`, `usecase/capture`.

| Aussage | Gefahren | Ergebnis |
|---|---|---|
| Umbruch nach `time.` | alle drei Aufrufe, vier Pakete | 0 Befunde, Exit 0 |
| Alias; Punkt-Import | `Now`, vier Pakete | 0 Befunde, Exit 0 |
| Rohstring-Import von `time` | Domain | 0 Befunde, Exit 0 |
| ohne Kommentare | `//`, `/* */` über zwei Zeilen, am Zeilenende, vier Pakete; `// "time"` in der Domain | 0 Befunde, Exit 0 |
| `uptime.Now` | ohne Import von `time`, vier Pakete | je 1 Befund, Exit 1 |
| Zeichenketten-Literal | `"nutzt time.Now hier"`, vier Pakete; `"time"` in der Domain | je 1 Befund, Exit 1 |
| Treiber; `internal/bootstrap`; andere Schicht als Rohstring; hinter `;` | drei Schichten | 0 Befunde, Exit 0 |
| Adapter derselben Seite; Driven Adapter → Inbound Port | `natsstream` → `systemclock`, `driving/http` → `driving/grpc`; `systemclock` → `port/inbound` | 0 Befunde, Exit 0 |

**Gegenproben zu §Vertrag** (je Exit 1): ein normaler Import von `systemclock` ergibt in der Domain `wrong-direction`, im Port `port-impurity`, im Use Case `app-impurity`, in `driving/http` `lateral-adapter`. Unter `composition_root` (`internal/bootstrap`) bleiben `time.Now()` und der Adapter-Import ohne Befund, Exit 0. `5 * time.Minute` und `time.After` bleiben erlaubt.

**Zusätzlich gesucht, weil der Vertrag „ohne Kommentare“ sagt:** Ein Kommentarzeichen in einem Literal könnte einen echten Aufruf verdecken. Das geschieht nicht. `g("http://x", time.Now())`, dasselbe als Rohstring, `"/*"` in der Zeile davor und die Rune `'"'` ergeben in allen vier Paketen je einen Befund, Exit 1.

## 3. Fixrunde nach dem Review

- **Wortgleichheit:** Punkt 3 aus dem Verdikt `architect-verdict-acheck-grenze-punkt-3-schluss` §1, aus `harness/sensors/a-check.md` und aus Plan §3, je 13 Zeilen: `cmp` Exit 0 in beiden Vergleichen.
- **`c67bc535`** fügt nur das Verdikt hinzu, **`039eedda`** ändert nur Vertrag und Plan. `.a-check.yml` bleibt unberührt, wie das Verdikt es sagt.
- **F-1 und F-2 des Reviews** sind im Vertrag genannt und beide nachgefahren (2.).
- **Die sechs neuen Zeilen in Plan §7** stimmen, soweit nachgefahren (Umbruch, Kommentare, `uptime.Now`, Literal). `time. Now()` und das Rohstring-Literal in der Domain habe ich nicht wiederholt. „Jede Schreibweise“ und „jeder Text“ sind im Plan als hergeleitet gekennzeichnet; keine Probe widerspricht.

## 4. Weitere Läufe

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make a-check` | 0 | `gesamt: 0 Befund(e)` |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `10 Zeilen stimmen` |
| `make doc-commits RANGE=6acbb357..039eedda` | 0 | `0 Befund(e)` |
| `make doc-immutable RANGE=6acbb357..039eedda` | 0 | `0 Befund(e)`; kein Form- und kein Umzugs-Commit in der Range |
| `make commit-traceability RANGE=6acbb357..039eedda` | 0 | `OK — 7 Commit(s)` |

Der fünfte Suchlauf ist am Stand `039eedda` gelesen: Die sechs Treffer sind die im Plan genannten Träger.

## 5. Entscheidungs-Konformität

| Regel | Befund |
|---|---|
| [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) Entscheidung 1: Domain ohne `time`, `internal/application/**` ohne Uhr-Aufruf, Dauern erlaubt | eingehalten — im Bestand kein Aufruf unter `internal/domain` und `internal/application` (`grep`); `time` importieren nur `exportmetrics` und zwei Testdateien |
| Entscheidung 2: Konfiguration | eingehalten — Muster je Schicht wie dort |
| Folgepflicht: eigener Slice, Vertrag nachgezogen | eingehalten |
| [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md), [`ADR-0068`](../plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md): Erweiterung nur mit ADR | eingehalten — keine neue Kante, die neue Regel trägt `ADR-0165` |
| `AGENTS.md` §4, zweite Regel: jede neue Zusage oder Grenze an einem Fall gefahren | eingehalten — Tabellen in Plan §7, hier wiederholt |

## 6. Plan gegen Diff

| Plan §3 | Diff |
|---|---|
| `.a-check.yml`, `harness/sensors/a-check.md`, `harness/README.md` §Sensors | wie geplant |
| `AGENTS.md` §4, `state.md`, zwei Verdikte (übernommen vom Architect) | wie genannt, dazu ein drittes Verdikt aus der Fixrunde, siehe V-1 |
| Testdateien: keine | keine |
| Ausschlüsse aus §1 | eingehalten — kein Go-Code, kein `a-check.mk`, kein `spec/`, keine weitere Regel |

## 7. Befunde für die Closure

Keiner blockiert.

- **V-1 (INFO):** Die Zeile „übernommen“ in Plan §3 nennt zwei Verdikte; der Diff bringt drei. Das dritte (`c67bc535`) steht im Plan an anderer Stelle (§2, §3, §7).
- **Haken zum Ausgang des Register-Eintrags:** setzt der Planner (1.).
- **Risiko aus §6:** Jede in §Vertrag und §Grenze Punkt 3 genannte Form ist gefahren, keine widerlegt; nicht jede in jedem Paket. Das trägt den Ausgang *entfallen*. Dass eine Probe den ersten Text widerlegt hat, gehört in die Begründung.
- **F-3 des Reviews:** `internal/application/` außerhalb von `port/` und `usecase/` prüft die Regel nicht. Dort liegt keine Go-Datei; §Grenze Punkt 1 deckt es. Antwort des Planners steht aus.
- **F-4 des Reviews:** Fortsetzung ohne Move nach `open/`; der Planner nennt sie in §7 unter „Was ging anders“.
- **Plan §5:** Der Lauf `ci` am gepushten Stand ist zu lesen, bevor der Slice schließt.
