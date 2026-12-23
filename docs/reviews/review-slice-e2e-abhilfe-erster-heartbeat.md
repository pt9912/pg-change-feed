# Review-Report: slice-e2e-abhilfe-erster-heartbeat — 2026-12-23

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier)

**Gegenstand:** Diff `0803f6a3..4480477b` (2 Commits, nicht gepusht): `4a8974d3` (Runner, Target-Vertrag, Abdeckungstabelle), `4480477b` (Belege, Suchlauf, Haken im Plan).

**Skill:** `.harness/skills/reviewer.md` @ 4480477b
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-23

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- Slice-Plan `slice-e2e-abhilfe-erster-heartbeat` (Stand `4480477b`)
- [`ADR-0112`](../plan/adr/0112-transformationsform-deklarative-regeln-vor-persistenz.md) Folgepflicht 5, [`ADR-0140`](../plan/adr/0140-routing-nichtanwendbarkeit-erreichbarkeit-und-abhilfe-grenze.md), [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md)
- [`LH-QA-POR-003`](../../spec/lastenheft.md), [`LH-FA-ADM-003`](../../spec/lastenheft.md) (Scope laut Plan)
- `AGENTS.md` §3 (Hard Rules)

**Benennung:** „Startfunktion“ und „Diagnosefunktion“ meinen die zwei neuen Funktionen des Runners. Ihre Namen stehen hier nicht ausgeschrieben; Grund ist F-1.

**Eigene Messungen** (2026-12-23; Exit-Code je Lauf direkt gelesen):

*Echte Läufe* am Image `:dev`, PostgreSQL 18, auf einem eigenen Klon am Stand `4480477b`, mit dem Kurzweg des Implementers aus dem committeten Runner erzeugt:

| Eingriff | Exit | Tragende Zeile |
|---|---|---|
| zweite Routing-Regel auf `region` (Beleg (b) des Plans) | 1 | `die erste Heartbeat-Zeile des neu gestarteten Prozesses trägt einen Fehlerzustand (error_class=schema)`; Diagnose 1-mal, `error_code=PCF-E4005`, `Zustand=exited Ausgang=1` |
| `docker kill` nach dem ersten Heartbeat (vom Implementer nicht gefahren) | 1 | `Feed-Container meldet Health-Status unhealthy, wollen healthy`; Diagnose 1-mal, `error_class=NULL`, `Zustand=exited Ausgang=137` |

*Shell-Verhalten* mit den Originalfunktionen (`cleanup` samt Trap, `bf_fail`, `bf_sql`, `bf_expect`, Start- und Diagnosefunktion) aus dem committeten Runner unter `set -euo pipefail` gegen ein nachgestelltes `docker`; die Frist ist für die Probe von 30 s auf 2 s gesetzt:

| Fall | Exit | Diagnosen | Log vor `compose down` |
|---|---|---|---|
| erste Zeile mit Klasse `storage` | 1 | 1 | ja |
| Zeile unverändert · Zeile fehlt | 1 · 1 | 1 · 1 | ja |
| `docker start` endet mit 3 | 3 | 1 | ja |
| Abfrage in der Warteschleife endet mit 2 | 2 | 1 | ja |
| Kommando nach dem Start endet mit 7 (`set -e`) | 7 | 1 | ja |
| `docker inspect` und `docker logs` scheitern beim Drucken | 1 | 1 | ja |
| Datenbank im Fehlerfall nicht abfragbar | 1 | 1 | ja |
| `bf_fail` nach gelöschter Marke | 1 | 0 | — |
| `bf_fail` in einer Subshell bei gesetzter Marke | 1 | 2 | ja |
| `SIGTERM` | 143 | 1 | ja |

*Träger und Zahlen:*

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `12 Zeilen stimmen` |
| SHA-256 des Runners an `4a8974d3`, `4480477b` und in der Notiz des Implementers vor dem vollen Lauf | 0 | dreimal `0469e6d5…`: der volle Lauf lief am committeten Runner |
| Kurzweg-Skript des Implementers gegen eines aus dem committeten Runner (`diff`) | 1 | nur der Kommentar über der Startfunktion weicht ab, wie §7 sagt |
| `docs/user/e2e-abdeckung.md` an `0803f6a3` und `4480477b` ohne Runner-Zeilennummer (SHA-256) | 0 | gleich (`ddee10ed…`) |
| `grep` nach DSN, Passwort und den drei Token-Werten in den Diagnosen (b), (c), (d) und im vollen Log | 1 | je 0 Treffer |

**Nicht wiederholt:** der volle `make test-integration`. Gelesen ist das Protokoll des Implementers (**übernommen**): Exit 0, Schlusszeile mit 21 Go-Zeilen und 59 Bash-Zeilen. Die Transformationsphase ist nur dort gefahren, und nur grün; sie ruft dieselbe Startfunktion auf. PostgreSQL 17 ist nicht gelaufen (Risiko im Plan §6 geführt).

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Die letzten zwei Suchlauf-Zeilen tragen den Suchraum ohne die Ausschlüsse, die der Plan darüber für alle nennt. Das Soll 10 des Stands `diff` wird falsch, sobald ein Review-, Verifikations- oder Register-Dokument einen der zwei Funktionsnamen nennt; `make suchlauf-nachmessen` endet dann rot, ohne dass sich am Gegenstand etwas geändert hat. | `AGENTS.md` §3.13 (Suchform) | Slice-Plan §3 · `diff 10 -n -E` … `-- .` | ja — `make suchlauf-nachmessen` nach dem ersten solchen Dokument (kein Gate) | Suchlauf-Soll ohne Record-Ausschluss |
| F-2 | INFO | §7 nennt „die Diagnose steht 0-mal im Log“ ohne den Befehl. Der Satz stimmt für die Zeilen der neuen Diagnose (`run-integration-tests: Diagnose —`: 0); das bloße Wort `Diagnose` trifft 6 Zeilen anderer Phasen. | `AGENTS.md` §3.12 Instanz A | Slice-Plan §7 · „Diagnose steht 0-mal im Log“ | nein — `grep -c` am Protokoll | Zählung ohne Befehl |
| F-3 | INFO | Die zweite Zeile der Tabelle „Warum sie nicht schwächer ist“ gilt nicht für jeden Zeitpunkt: endet der Prozess erst, nachdem `healthy`, `error_class` und die persistierte Zeile gelesen sind, oder nach `healthy` mit einer anderen Klasse als `schema` bei schon persistierter Zeile, bleibt die Abhilfe-Prüfung grün. Das war vor dem Diff ebenso; rot würde erst der nächste `bf_enable`, dann ohne Diagnose (gelesen, nicht gefahren). | `AGENTS.md` §3.12 Instanz B | Slice-Plan §3 · „zweiter Fehler nach dem ersten Heartbeat“ | nein — Lesen des Runners | Aussage breiter als ihre Messung |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Prüfform gegen die alte | ohne Befund, nicht schwächer: alle früheren Prüfungen stehen unverändert dahinter, die neue wird bei jeder Klasse rot (die alte nur bei `schema`). Am Server-Code gelesen: Beat und Fehler-Meldung setzen beide `heartbeat_at`, der Heartbeat-Zug ist vor der Fehler-Meldung beendet, sonst schreibt im Server nichts die Zeile. Die Health-Frist von 60 s beginnt jetzt nach dem ersten Heartbeat; davor steht dafür die engere Frist von 30 s |
| Vorbedingung „alter Prozess beendet“ | ohne Befund: beide Phasen prüfen den beendeten Container vor dem Start, `compose.yaml` trägt `restart: "no"` |
| `set -e`, `pipefail`, `cleanup`-Trap | ohne Befund: Exit-Code bleibt erhalten, Diagnose genau einmal und vor dem Abräumen, auch bei scheiterndem Drucken (Tabelle oben) |
| Subshells | ohne Befund: eine Doppeldiagnose entsteht nur bei `bf_fail` in einer Subshell; zwischen Setzen und Löschen der Marke steht kein solcher Aufruf |
| Löschen der Marke | ohne Befund: beide Aufrufer löschen sie direkt nach der wiedererschienenen Zeile, die Diagnosefunktion beim Drucken; Fall (a) und die Folgephasen laufen ohne Marke |
| Zugangsdaten | ohne Befund: im Fenster läuft der Container mit den Werten aus `compose.yaml` (jede Override-Phase stellt ihn davor wieder her), in den Logs steht keiner davon |
| Kommentare im Runner (`AGENTS.md` §3.7) | geprüft, ohne Befund |
| `harness/targets/test-integration.md` | geprüft, ohne Befund: beide Absätze beschreiben das gelesene Verhalten |
| `docs/user/e2e-abdeckung.md` | geprüft, ohne Befund: nur Zeilennummern bewegt, Erzeugnis des Runners |
| `ADR-0112`, `ADR-0140` | geprüft, ohne Befund: die Abhilfe-Zusagen sind unverändert geprüft |
| Docker-only, Traceability, Commit-Schnitt | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Suchlauf-Soll ohne Record-Ausschluss · Zählung ohne Befehl · Aussage breiter als ihre Messung

## Verdikt

**Merge-blockierend:** nein. Eine Fixrunde am Implementer ist nicht nötig; alle drei Findings betreffen den Plan-Text, F-1 geht an den Planner für die Closure.

**Offen für den Planner:** Die Checkbox „Review durchgeführt“ im Slice-Plan ist nicht nachgezogen. Der Skill weist das dem Reviewer zu; dieser Lauf hatte kein Edit-Werkzeug, und eine Textänderung über die Shell schließt `AGENTS.md` §3.1 aus.

**Übergabe:** Die Finding-Klassen gehen in die Slice-Closure §7. Dieser Report ist ein Lauf-Beleg und ersetzt keine Verifikation — DoD-/Spec-Konformität prüft der Verifier separat.
