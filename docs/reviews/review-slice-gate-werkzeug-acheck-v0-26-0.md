# Review-Report: slice-gate-werkzeug-acheck-v0-26-0 — 2026-12-24

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier)

**Gegenstand:** Diff `8e6d5af6..03a173d4` (3 Commits, nicht gepusht): `ef17150c` (Reichweiten-Urteil im Plan), `96374bc9` (Pin), `03a173d4` (Belege und Suchlauf)

**Skill:** `.harness/skills/reviewer.md` @ 03a173d4
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-24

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

**Eingangs-Kontext:**

- Slice-Plan `slice-gate-werkzeug-acheck-v0-26-0` (Stand `03a173d4`)
- [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md), [`ADR-0068`](../plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md), [`ADR-0040`](../plan/adr/0040-clockport.md), [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md), [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md)
- `harness/targets/pin-stale.md` §Bump eines Gate-Werkzeugs, `harness/sensors/a-check.md`, `.a-check.yml`
- [`AGENTS.md`](../../AGENTS.md) §3
- Changelog und Quelltext von `pt9912/a-check`, Tags `v0.23.2` bis `v0.26.0`; Logs und Ausgaben des Implementer-Laufs
- Keine `LH-*`-ID berührt (Harness-Werkzeug)

## Eigene Messungen

**Reichweite je Version** — `git diff <Vorgänger-Tag> <Tag>` über Go-Quelltext ohne Tests, `go.mod`, `go.sum`, `Dockerfile`; Tags lokal gleich `git ls-remote --tags`:

| Version | Befund am Quelltext | Urteil des Plans |
|---|---|---|
| 0.23.3 | nur `Dockerfile` (Go 1.27.2 auf 1.27.3) | hält |
| 0.23.4 | `cli.go`, `rules.go`: Ursache im Port-Scope-Hinweis; `Evaluate` und `ruleFor` unberührt | hält |
| 0.24.0 | `acknowledge` nur in `decodeLayerObject`; dieses Repo nutzt Glob-Listen; `AckPortScope` liest nur der Hinweis; Basis-Images | hält |
| 0.25.0 | `importTarget` führt ohne `Pre` auf dasselbe `targetLayer`; `layerListFindings` liefert ohne `forbidden_constructs` und `allowed_imports` nichts; `CycleFindings`, `CoverageFindings`, `RootFindings`, `ImplementsFindings`, `BuildImports` hängen an ihrem Schlüssel; die Go-Import-Muster sind unverändert; `UncoveredFiles` entfernt nur Dubletten aus Build-Dateien | hält |
| 0.26.0 | `layerOfTarget` ohne `target_by_file` ist `layerOfCand`; der Zusatz `Treffer:` entsteht nur aus einem Regex-`constructs`; der Changelog führt beides unter *Unreleased* | hält |

**Vergleich `2368f7b3…` gegen `dee4e097…`** auf eigenen Kopien von `git archive 8e6d5af6`, Aufruf wie in `a-check.mk`, stdout und stderr mit `cmp`:

| Fall | Beim Implementer | Exit alt/neu | Befunde alt/neu | stdout, stderr |
|---|---|---|---|---|
| unveränderter Baum | ja | 0/0 | 0/0 | gleich |
| `domain` → `ports` | ja | 1/1 | 1/1 | gleich |
| `driving/http` → `driven/natsnotify` | ja | 1/1 | 1/1 | gleich |
| Datei ohne Schicht | ja | 0/0 | 0/0 | gleich |
| `ports` → `app` | nein | 1/1 | 1/1 | gleich |
| Testdatei (`_test.go`, externes Testpaket) in `domain` → `ports` | nein | 1/1 | 1/1 | gleich |
| Build-Tag, Generator-Kopf, CRLF; `domain` → `contract` und → `internal/bootstrap` | nein | 1/1 | 1/1 (`contract`) | gleich |
| `examples` → `adapters` und `app` → `tooling` | nein | 1/1 | 2/2 | gleich |
| `port/outbound` → `port/inbound`; Fremdmodul und `time` in `domain` | nein | 0/0 | 0/0 | gleich |
| syntaktisch kaputte Go-Datei | nein | 0/0 | 0/0 | gleich |
| Pfade unter `testdata` und `vendor` mit Schichtnamen im Pfad | nein | 1/1 | 2/2 | gleich |
| `.a-check.yml` fehlt | nein | 2/2 | 0/0 | gleich |
| Kanten `domain` → `ports` → `domain`, Scan | nein | 0/0 | 0/0 | gleich |
| dieselben Kanten, `--print-graph` | nein | 0/0 | — | stdout gleich; stderr neu mit Zyklus-Hinweis, wie der Plan sagt |
| Regex-`constructs` `os\.Getenv` | nein | 1/1 | 17/17 | stdout neu mit `Treffer:`, wie der Plan sagt |
| `tech` `^time$`, Zonen `internal/adapters`, `tools/`, `examples/` | nein | 1/1 | 4/4 | gleich (siehe F-1) |

**Weitere Läufe:** `docker buildx imagetools inspect` für `:v0.26.0` und `:latest`: beide Index-Digest `sha256:dee4e097…fa81db`, `:v0.23.2` ist `sha256:2368f7b3…94f422`; Label am neuen Digest `0.26.0`. `make a-check` Exit 0 (`gesamt: 0 Befund(e)`), `make a-check-graph` Exit 0, `make pin-stale-acheck` Exit 0 (`OK`). `make suchlauf-nachmessen` auf dem Plan: Exit 0, `12 Zeilen stimmen`.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Die Meldung zur `time`-Regel nennt nur `forbidden_constructs` und „v0.23.2 lehnt denselben Eintrag mit Exit 2 ab“; das liest sich, als mache erst v0.26.0 die Regel ausdrückbar. Beide Stände melden den Import schon über `tech` mit `^time$` (eigener Lauf: Exit 1/1, dieselben vier Befunde in `domain` und `app`), und der Implementer hat eine `tech`-Probe gefahren (`zt-tech`, 17/17 Befunde), die im Plan fehlt. | [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md), `AGENTS.md` §3.12 | Slice-Plan §7 · „v0.23.2 lehnt denselben Eintrag mit Exit 2 ab“ | nein — kein Gate; Nachfahren der Probe | Messung unvollständig berichtet |
| F-2 | INFO | Die Zeile „Importformen“ nennt 4/4 Befunde, aber nicht, welche Form keiner der Stände meldet: der Rohstring-Import eines Adapters und der Import hinter `import (…;` fehlen, und einer der vier Befunde trifft Text in einem Zeichenketten-Literal. Die Reichweite ist gleich; `harness/sensors/a-check.md` §Grenze nennt die Lücke nicht. | Maintainability | Slice-Plan §3 · „Importformen (Alias, Punkt, Rohstring, Block, Kommentar) in `domain`“ | nein | Messwerkzeug-Grenze unbenannt |
| F-3 | INFO | Die Tabelle zeigt, dass kein Stand `driving/http` → `driving/grpc` meldet; der Sensor-Vertrag sagt „Adapter sind lateral getrennt“ ohne diese Einschränkung. Der Punkt fehlt in „Gemeldet, nicht geändert“. Bestand, außerhalb des Diffs. | `AGENTS.md` §3.13 | Slice-Plan §3 · „von beiden Ständen nicht gemeldet“; `harness/sensors/a-check.md` · „Adapter sind lateral getrennt“ | nein | Messwerkzeug-Grenze unbenannt |

## Die gemeldeten Punkte aus §7 — sachlich geprüft

| Punkt | Ergebnis |
|---|---|
| `time`-Regel über `forbidden_constructs` | Zahlen stimmen (Exit 2 alt, Exit 1 mit vier Befunden neu, einer aus der eingebauten Datei); unvollständig, siehe F-1. Für die Entscheidung: `forbidden_constructs` prüft Text, `tech` das Import-Symbol. Eine Datei in `domain` mit `const zz = "time"` und ohne Import wird in v0.26.0 als `forbidden-construct` gemeldet. `tech` wirkt dagegen auf jede Schicht außerhalb seiner Zonen |
| `time` in `exportmetrics/service.go` und zwei Testdateien | stimmt; `git grep` und beide Proben nennen dieselben drei Dateien (`exportmetrics/service.go`, `exportmetrics/service_test.go`, `capture/service_test.go`) |
| `core-impurity`, `tech-leak`, `construct-leak` können an der geltenden `.a-check.yml` nicht feuern | stimmt; `InferRole` gibt die Rolle `domain` nur für den Namen `core`, `tech` und `constructs` sind nicht gesetzt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `a-check.mk` | geprüft, ohne Befund — eine Zeile, Digest ist der Index-Digest von v0.26.0, keine zweite Fundstelle |
| Plan §3, Urteil je Version | geprüft, ohne Befund — kein Gegenbeispiel im Quelltext oder in 15 Scans und zwei `--print-graph`-Läufen |
| Plan §3 und §7 gegen Logs und Ausgaben | geprüft, ohne Befund außer F-1, F-2 — Exits und Zählungen je Fall stimmen (416 und 639 an den Ausgabedateien nachgezählt); beide `make gates`-Exit-Dateien `0` |
| Bump-Regel `harness/targets/pin-stale.md` | geprüft, ohne Befund — Urteil je Version in `ef17150c`, vor dem Pin-Commit; keine Erweiterung, also kein Architect-Artefakt nötig |
| Suchlauf (`AGENTS.md` §3.13) | geprüft, ohne Befund — breiter gesucht nach `a-check` mit Versionsnummer, Digest-Anfängen, Regelnamen, `--print-*`, `time`-Import; kein weiterer Träger des gehobenen Stands. `ADR-0051` P6 nennt einen noch älteren Digest (`Accepted`, Stand der Abfassung) |
| `.a-check.yml`, `harness/`, `spec/`, ADRs | geprüft, ohne Befund — im Diff unberührt; keine Gate-Lockerung (§3.6), keine ADR-Änderung (§3.5) |
| Commit-Schnitt | geprüft, ohne Befund — Urteil, Pin, Belege getrennt; jede Message nennt eine `ADR-*`-Kennung, keine `SPEC-*`/`ARC-*` im Betreff |
| Hard Rules §3.1, §3.7, §3.11 | geprüft, ohne Befund — kein Skript, kein neuer Kommentar, kein host-lokaler Pfad im Diff |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Messung unvollständig berichtet · Messwerkzeug-Grenze unbenannt

## Verdikt

**Merge-blockierend:** nein. „Keine Reichweiten-Änderung“ hält für alle fünf Versionen.

**Übergabe:** Keine Fixrunde nötig. F-1 geht an den Architect, bevor er über die `time`-Regel entscheidet, und an den Planner für §7 bei der Closure; F-2 und F-3 an den Planner. Die DoD-Zeile „Review durchgeführt“ hat dieser Lauf nicht abgehakt: sein Auftrag erlaubt nur den Report. Der Planner zieht sie nach. DoD und Spec prüft der Verifier.
