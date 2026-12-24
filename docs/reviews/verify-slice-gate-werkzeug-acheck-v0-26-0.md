# Verifikation slice-gate-werkzeug-acheck-v0-26-0

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-24 · **Stand:** `e3e51bd4`, Diff `8e6d5af6..e3e51bd4` (4 Commits), nicht gepusht.
**Gegenstand:** Slice-Plan `slice-gate-werkzeug-acheck-v0-26-0` gegen seine DoD, [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md) und den Diff.
**Eingang:** Belege des Implementers (Plan §3, §7; Protokolle samt Exit-Dateien); Review [`review-slice-gate-werkzeug-acheck-v0-26-0.md`](review-slice-gate-werkzeug-acheck-v0-26-0.md) (F-1 LOW, F-2 und F-3 INFO).
**Bezug:** [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md), [`ADR-0068`](../plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md), [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md); keine `LH-*`-ID berührt (Harness-Werkzeug).

## Verdikt: BESTANDEN

Beide Liefer-Punkte sind erfüllt. Aus Sicht der Verifikation steht dem Push nichts entgegen, sofern `make gates` am letzten Commit dieses Laufs grün ist. Offen sind die Läufe nach dem Push und die Closure des Planners.

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg |
|---|---|---|
| Liefer-Punkt 1: Reichweite je Version, vor dem Pin-Commit | erfüllt | Die Tabelle trägt für alle fünf Versionen ein Urteil mit Beleg; sie steht in `ef17150c`, dem Vorgänger des Pin-Commits `96374bc9`. Der verlangte Vergleich (`wrong-direction`, `lateral-adapter`, Datei ohne Schicht) ist selbst wiederholt: gleiche Befundzeilen, gleicher Exit (2.) |
| Liefer-Punkt 2: Hebung | erfüllt | `a-check.mk` trägt `sha256:dee4e097…fa81db`; die Registry nennt ihn als Index-Digest von `:v0.26.0` (`linux/amd64`, `linux/arm64`), das Label am Digest ist `0.26.0`. Alle drei Ziele Exit 0, Graph alt gegen neu gleich |
| `make gates` grün | erfüllt | Zwei Läufe des Implementers, 08:07 und 08:09: Exit-Dateien `0`, die Protokolle nennen den neuen Digest und `gesamt: 0 Befund(e)`. Der eigene Lauf am letzten Commit steht in der Rückmeldung, weil er danach läuft |
| Review durchgeführt | erfüllt | Report in `e3e51bd4`, 0 HIGH, 0 MEDIUM; Haken von diesem Lauf gesetzt |
| Läufe nach dem Push (`ci`, `e2e` 17 und 18, `examples`; Plan §5) | noch offen | erst nach dem Push möglich |
| Closure-Notiz, Register, Risiko-Ausgang, Paarungen | noch offen | Planner-Arbeit |

## 2. Eigene Läufe

Exit-Codes direkt gelesen, ohne Pipe.

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make a-check` | 0 | `gesamt: 0 Befund(e)` |
| `make a-check-graph` mit neuem und mit altem Digest | 0, 0 | Mermaid-Ausgabe (25 Zeilen, ohne die Kommandozeile von `make`) und stderr: `cmp` je Exit 0 |
| `make pin-stale-acheck` | 0 | `OK          A_CHECK_IMAGE (ghcr.io/pt9912/a-check:latest) == sha256:dee4e097…` |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `12 Zeilen stimmen` |
| `make doc-commits RANGE=8e6d5af6..e3e51bd4` | 0 | `0 Befund(e)` |
| `make doc-immutable RANGE=8e6d5af6..e3e51bd4` | 0 | `0 Befund(e)`; kein Form- und kein Umzugs-Commit in der Range |

**Vergleich `2368f7b3…` (Label 0.23.2) gegen `dee4e097…` (Label 0.26.0)** auf Kopien von `git archive e3e51bd4` im Scratchpad, Aufruf wie in `a-check.mk`, stdout und stderr je Fall mit `cmp`. In jeder Zeile sind stdout, stderr und Exit gleich:

| Fall | Exit alt/neu | Befunde | Regel oder Hinweis |
|---|---|---|---|
| unveränderter Baum | 0/0 | 0 | — |
| `domain/model` → `port/outbound` | 1/1 | 1 | `wrong-direction` |
| `driving/http` → `driven/natsnotify` | 1/1 | 1 | `lateral-adapter` |
| `driven/telemetry` → `driving/http` | 1/1 | 1 | `lateral-adapter` |
| `usecase/capture` → `driven/postgresstorage` | 1/1 | 1 | `app-impurity` |
| `port/outbound` → `driven/systemclock` | 1/1 | 1 | `port-impurity` |
| `wrong-direction`, `lateral-adapter` und `app-impurity` zusammen | 1/1 | 3 | je einer |
| Datei ohne Schicht, ohne Import | 0/0 | 0 | Abdeckungs-Hinweis auf stderr |
| Datei ohne Schicht → `domain` | 1/1 | 1 | `wrong-direction` und Hinweis |
| unbekannter Schlüssel in `.a-check.yml` | 2/2 | 0 | Konfigurationsfehler |
| `edges` auf `ports` → `domain` verkürzt | 1/1 | 416 | wie im Plan |
| dasselbe ohne `composition_root` | 1/1 | 639 | wie im Plan |
| `driven/telemetry` → `driven/natsstream` | 0/0 | 0 | von beiden Ständen nicht gemeldet, siehe V-1 |

**Wird das Gate rot?** `make a-check` in den Kopien, mit dem Digest aus `a-check.mk`:

| Kopie | Exit von `make` | Ausgabe |
|---|---|---|
| unverändert | 0 | `gesamt: 0 Befund(e)` |
| `wrong-direction` | 2 | `internal/domain/model/zz_v.go:3: wrong-direction: domain -> ports …` |
| `lateral-adapter` | 2 | `internal/adapters/driving/http/zz_v.go:3: lateral-adapter: …` |
| `app-impurity` | 2 | `internal/application/usecase/capture/zz_v.go:3: app-impurity: …` |
| alle drei | 2 | `gesamt: 3 Befund(e)` |

Exit 2 ist der von `make`; a-check selbst endet mit 1 (`Fehler 1`).

**Quelltext von a-check:** Die sechs Tags zeigen lokal und auf dem Remote auf denselben Commit. Gelesen sind der Diff von 0.24.0 und der von `rules.go` über 0.25.0 und 0.26.0: `AckPortScope` liest nur der Hinweis, `layerOfTarget` fällt ohne `target_by_file` auf `layerOfCand` zurück. 0.23.3 ändert laut `git diff --stat` allein das `Dockerfile`. Das stützt die Urteile der Tabelle; den Diff von 0.23.4 und die übrigen Dateien von 0.25.0 und 0.26.0 habe ich nicht gelesen, sie deckt das Review.

## 3. Entscheidungs-Konformität

| Regel | Befund |
|---|---|
| [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md): a-check als Maschinenform, im `make gates`-Bündel, digest-gepinnt, Hebung als bewusster Commit | eingehalten — `GATE_CHECKS += a-check`, netzloser Read-only-Aufruf unverändert, eigener Commit `96374bc9` |
| Fitness Function derselben ADR (`wrong-direction`, `port-impurity`, `app-impurity`, `lateral-adapter`) | feuert unter v0.26.0 an eingebauten Verstößen; `core-impurity` und `tech-leak` sind an der geltenden `.a-check.yml` nicht auslösbar (übernommen aus Plan §7, vom Review bestätigt) |
| [`ADR-0068`](../plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md): keine Erweiterung der Architekturregel ohne ADR | eingehalten — `.a-check.yml` im Diff unberührt |
| [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md): Index-Digest | eingehalten |
| Bump-Regel in `harness/targets/pin-stale.md` | eingehalten — Urteil vor dem Pin, keine Erweiterung, also kein Architect-Artefakt nötig |

## 4. Plan gegen Diff

| Plan §3 | Diff |
|---|---|
| `a-check.mk`: neuer Digest, die eine Fundstelle | eine Zeile geändert, kein alter Digest außerhalb des Bestands |
| `harness/sensors/a-check.md`: nur falls gemessen | unberührt; Ausgabe und Ausgänge sind gleich |
| Testdateien: keine | keine |
| nicht genannt | nur Plan und Review-Report; `.a-check.yml`, `harness/`, `spec/`, ADRs und Go-Quelltext unberührt |

Jeder Ausschluss aus §1 ist eingehalten.

## 5. Befunde für die Closure

Keiner blockiert.

- **V-1 (INFO, erweitert F-3 des Reviews):** Auch `driven` → `driven` meldet kein Stand (`telemetry` → `natsstream`, Exit 0/0). Der Plan nennt nur `driving` → `driving`. In den gefahrenen Proben kam `lateral-adapter` nur zwischen `driving` und `driven`; der Satz „Adapter sind lateral getrennt“ in `harness/sensors/a-check.md` reicht weiter. Bestand, keine Folge der Hebung.
- **F-1 des Reviews bestätigt:** Mit `forbidden_constructs` endet v0.23.2 mit Exit 2 und v0.26.0 mit Exit 1 (vier Befunde), wie der Plan sagt. Mit `tech` und `^time$` melden beide Stände dieselben vier Stellen, Exit 1/1. Die `time`-Regel war also schon mit v0.23.2 ausdrückbar; §7 sollte das bei der Closure nennen. Die Frage selbst liegt beim Architect und gehört nicht zur DoD.
- **Risiko aus §6:** Ausgang offen bis Closure. Der Satz „deckt drei Befundklassen“ ist enger als die Messung: Verglichen sind inzwischen auch `app-impurity`, `port-impurity` und der Konfigurationsfehler.
