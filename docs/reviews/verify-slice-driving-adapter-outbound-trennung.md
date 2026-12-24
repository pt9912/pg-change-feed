# Verifikation slice-driving-adapter-outbound-trennung

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-24 · **Stand:** `4459c75e`, Diff `65ac11a0..4459c75e` (12 Commits), nicht gepusht.
**Gegenstand:** Slice-Plan `slice-driving-adapter-outbound-trennung` gegen seine DoD, die Entscheidungen und den Diff; besonders der Nachtrag `dacd8862`, `66d02a8a`, `4459c75e`, der kein eigenes Review hatte.
**Eingang:** Belege des Implementers (Plan §3, §7); die Reviews [`review-slice-driving-adapter-outbound-trennung.md`](review-slice-driving-adapter-outbound-trennung.md) und [`review-slice-driving-adapter-outbound-trennung-fixrunde.md`](review-slice-driving-adapter-outbound-trennung-fixrunde.md); das Verdikt [`architect-verdict-adr-0166-schlussfassung.md`](architect-verdict-adr-0166-schlussfassung.md).
**Bezug:** [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md), [`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md), [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md), [`ADR-0042`](../plan/adr/0042-transport-typen-am-port.md), [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md); keine `LH-*`-ID berührt.

## Verdikt: BESTANDEN, eine Frage vor dem Push

Alle drei Liefer-Punkte sind erfüllt, und der Nachtrag hält technisch. Offen ist V-1: `ADR-0167` wurde nach `Accepted` in §Status und §Entscheidung geändert. Das ist eine Frage an Architect und Nutzer, und sie gehört vor den Push, weil sich der Commit danach nicht mehr ohne Umschreiben der Historie ändern lässt. An Code und Konfiguration ändert die Antwort nichts.

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg |
|---|---|---|
| Liefer-Punkt 1: Log-Paket mit Alias | erfüllt | `logport/log.go` unterscheidet sich von `port/outbound/log.go` aus `65ac11a0` nur in Paketname und Paket-Kommentar; `port/outbound` führt zwei Aliase. Genau sieben Dateien unter `driving` importieren noch `port/outbound`, die im Plan genannten. `make test` Exit 0 |
| Verhaltensgleich | erfüllt | 17 Dateien unter `driving` an beiden Ständen verglichen, ohne Kommentare und ohne die Importzeilen von `outbound` und `logport`, `outbound.LogPort` und `outbound.NoopLog` umbenannt: alle 17 byte-gleich (`cmp`). Sonst ändern sich in Go nur die zwei `log.go`. Niemand weist `NoopLog` etwas zu |
| Liefer-Punkt 2: Getrennte Schichten | erfüllt | Bestand `gesamt: 0 Befund(e)`, Exit 0; die drei Mutationen rot mit und grün ohne die neue Regel (2.) |
| Liefer-Punkt 3: Vertrag und Index | erfüllt | Texte wortgleich mit dem Verdikt (3.); `ADR-0166` und `ADR-0167` stehen in §Bindung und in der Index-Zeile. Eine Lücke in §Grenze: V-2 |
| `make gates` Exit 0 | erfüllt | Läufe des Implementers übernommen aus dem Plan; der eigene Lauf am letzten Commit steht in der Rückmeldung, weil er danach läuft |
| Review durchgeführt | sachlich erfüllt, Haken fehlt | zwei Reports, zuletzt 0 HIGH, 0 MEDIUM; der Nachtrag danach ist hier geprüft |
| Ausgang für `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot` | **offen** | `state.md`: offen, 3×; die Entscheidung liegt beim Nutzer |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | noch offen | Planner-Arbeit |

## 2. Bewusstes Brechen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort (`--network none`, read-only), je Fall eine eigene Kopie aus `git archive 4459c75e` im Scratchpad; Exit-Codes direkt gelesen. „Alt“ ist `.a-check.yml` aus `65ac11a0`, „Fixrunde“ die aus `ffa226c0`, „neu“ die aus `4459c75e`.

| Eingebaut | neu | Gegenprobe |
|---|---|---|
| nichts | 0 Befunde, Exit 0 | alt: 0 Befunde, Exit 0 |
| Import von `port/outbound` in `driving/http` | `wrong-direction`, Exit 1 | alt: Exit 0 |
| Import von `port/outbound` in `driving/grpc` | `wrong-direction`, Exit 1 | alt: Exit 0 |
| `time.Now()` in `port/outbound` | `forbidden-construct`, Exit 1 | neu ohne die Zeile `outbound`: Exit 0. Alt: Exit 1 als `port-impurity`, die Regel gab es dort schon |
| `time.Now()` in `internal/application/helper` | `forbidden-construct`, Exit 1 | Fixrunde: Exit 0; neu ohne die Zeile `application`: Exit 0 |
| `time.Since`, `time.Until` ebenda | je `forbidden-construct`, Exit 1 | — |
| `time.Now()` in `internal/util`; `5 * time.Minute` in `helper` | je Exit 0, wie gewollt | — |
| Import von `port/outbound` in `replication/receive` | Exit 0, die Ausnahme | neu ohne die Kante: 3 Befunde in `mapper.go`, `mapper_test.go`, `receive.go` |
| Alias auf `SchemaStorePort` in `port/inbound` | `wrong-direction`, Exit 1 | — |
| je einer der vier Testeinträge in `composition_root` entfernt | je 1 Befund, Exit 1 | — |
| Go-Baum `internal` aus `65ac11a0` | 14 Befunde, Exit 1, wie Plan §3 | — |

**Kein Verlust, eigene Matrix:** 2021 eingebaute Dateien: 43 Verzeichnisse importieren je die 42 anderen, `pgx` und `net/http` und rufen die drei Wanduhr-Funktionen auf. Dabei sind Auffangpakete auf drei Ebenen, je ein Unterpaket darin, `internal`, `internal/application`, `internal/adapters`, `port`, `driving` und `driven` selbst, `gen`, `tools`, `examples`, `cmd` und `test/integration`.

| Konfiguration | Dateien mit Befund | dort rot, neu grün |
|---|---|---|
| alt | 933 | **0** |
| Fixrunde | 1223 | **0** |
| neu | 1247 | — |

Neu rot gegenüber der Fixrunde sind 24 Dateien, alle vom erwarteten Typ: 9 Wanduhr-Aufrufe unter `internal/application` und 15 Importe zwischen solchen Paketen und Paketen, die nur in `internal` liegen. Die Zahlen 789 und 1096 aus `ADR-0167` habe ich nicht wiederholt, weil die 39 Verzeichnisse dort nicht einzeln genannt sind; die Aussage „kein Verlust“ bestätigt die eigene Matrix.

## 3. Nachtrag nach dem Re-Review

- **Konfiguration:** Der Block in Plan §3 ist byte-gleich mit `.a-check.yml` (`cmp`). Gegen Verdikt §2 weicht die Datei genau an den drei Stellen ab, die Verdikt §5 nennt, und jede Zeile dieser drei Blöcke steht wörtlich in der Datei.
- **Vertrag:** §Vertrag und §Grenze Punkt 3 sind Verdikt §3 mit den zwei Ersetzungen aus §5. Unterschiede gibt es nur im Zeilenumbruch und, in Plan §3, in der ADR-Kennung ohne Link; der Plan kündigt das an.
- **Aussagen des neuen Texts**, an der Matrix gelesen: Kein Paket ohne eigene Schicht erreicht eine der übrigen Schichten oder wird von ihr erreicht, außer aus `composition_root`. Die Regelnamen stimmen: `app-impurity` und `port-impurity` nur bei Importen von Paketen unter `internal/adapters/` ohne eigene Schicht, `lateral-adapter` nur zwischen ihnen, sonst `wrong-direction`. Die genannten grünen Fälle sind grün: zwei Pakete unter `internal/application/`, `internal/util` → `internal/bootstrap`, Importe von `cmd` und `test/integration`.
- **Bekannte Lücke im Verdikt, bestätigt:** `internal/application/helper` → `internal/adapters/pgutil` ist jetzt `app-impurity`. Verdikt §5 sagt „gleiches Ergebnis wie dort“, §4 nennt `wrong-direction`. Vertrag und Plan §7 nennen den richtigen Namen; der Lauf bleibt rot. Keine Aktion nötig.
- **N-1:** geschlossen, siehe 2. **N-3:** als Grenze im Vertrag.
- **N-2:** geschlossen. Die vier Sätze stehen an den Stellen, die `ADR-0167` nennt; eine Suche über alle ADRs fand keinen weiteren geltenden Import-Satz dieser Art. `ADR-0039` trägt einen, ist aber ganz abgelöst. Der ADR-Index nennt alle vier Teilablösungen.

## 4. Weitere Läufe

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make test` | 0 | 55 Pakete `ok`, kein `FAIL` |
| `make test-replication`, danach `make test-store` | 0 / 0 | je `DB-Adapter-Coverage 82.70% erfuellt Schwelle 80%`, kein `FAIL` |
| `make fmt-check` | 0 | `359 Go-Dateien geprüft, alle formatiert` |
| `make kommentar-kennungen DIFF=65ac11a0` | 0 | kein Kandidat |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `23 Zeilen stimmen` |
| `make doc-commits RANGE=65ac11a0..4459c75e` | 0 | `0 Befund(e)` |
| `make commit-traceability RANGE=65ac11a0..4459c75e` | 0 | `OK — 12 Commit(s)` |
| `make doc-immutable RANGE=65ac11a0..4459c75e` | 0 | `0 Befund(e)`; das Modul liest nur MR-Einträge und sagt zu V-1 nichts |

## 5. Entscheidungs-Konformität

| Regel | Befund |
|---|---|
| `ADR-0166` Entscheidung 1 bis 3, 5 | eingehalten |
| `ADR-0166` Entscheidung 4 in der Fassung von `ADR-0167` Entscheidung 1 bis 4 | eingehalten — Schichten, Kanten und Wanduhr-Zeilen wie dort |
| `ADR-0165` Entscheidung 1: ganz `internal/application/**` | eingehalten, jetzt auch außerhalb von `port/` und `usecase/` |
| `ADR-0042`, `ADR-0041` | eingehalten; abgelöst sind nur die benannten Teile |
| `spec/architecture.md` §2 | eingehalten — jede deklarierte Kante steht in der Tabelle; die Kante `driven` → `inbound` (ein Test) nennt der Vertrag als Prüfpflicht des Reviews |
| `AGENTS.md` §3.3, §3.6 | eingehalten — kein Umzug im Diff; keine Lockerung (2.) |
| `AGENTS.md` §3.5 | **abgewichen**, V-1 |
| `AGENTS.md` §4, zweite Regel | eingehalten bis auf V-2 |

## 6. Plan gegen Diff

| Plan | Diff |
|---|---|
| §3, Dateitabelle | wie geplant: 19 Go-Dateien, `.a-check.yml`, Vertrag, Index |
| §1, `spec/architecture.md` „schon nachgezogen“ | der Diff ändert §2 der Sicht (`0ea29659`, Architect), siehe V-3 |
| §1, übrige Ausschlüsse | eingehalten — `mapper.go`, Driven Adapter, Use Cases und Bootstrap unverändert |
| §3, Suchlauf | jede Zahl stimmt; der genannte Rest ist gelesen und trifft zu |
| §3, Commit-Folge | eingehalten: erst Go, dann Konfiguration |

## 7. Befunde

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | MEDIUM | `ADR-0167` ist seit `0ea29659` `Accepted`. `dacd8862` ändert in derselben Datei §Status, §Entscheidung (dritte Auffangschicht, eigener Punkt zum Wanduhr-Verbot), §Verglichene Alternativen und die Messwerte. `AGENTS.md` §3.5 und der Schlusssatz der ADR selbst verlangen dafür eine neue ADR; eine Ausnahme für nicht gepushte ADRs steht nirgends, und weder Verdikt noch Commit begründen das Vorgehen. Inhaltlich ist die neue Fassung richtig. | Architect und Nutzer, vor dem Push: die Commits so ordnen, dass die ADR nur in ihrer Schlussfassung entsteht, eine Folge-ADR schreiben oder die Ausnahme ausdrücklich festhalten |
| V-2 | LOW | §Vertrag sagt das Wanduhr-Verbot jetzt für „jedes weitere Paket unter `internal/application/`“ zu. §Grenze Punkt 3 nennt Alias, Punkt-Import und Umbruch aber nur „in Ports und Use Cases“ und den Import eines Treibers nur für „Domain, Ports oder Use Cases“. In `internal/application/helper` sind Alias, Umbruch und `pgx` ebenso grün (gemessen, je Exit 0). Ebenso ungenannt und grün: ein Paket direkt unter `internal/adapters/` und sein eigenes Unterpaket. Heute liegt dort keine Go-Datei. | Architect: Wortlaut, oder Annahme der Lücke mit Grund |
| V-3 | INFO | Plan-Kopf und §1 sagen, `spec/architecture.md` sei mit `ADR-0166` schon nachgezogen und werde nur gehalten. Die Sicht ändert sich in dieser Range durch den Architect, zu Recht (F-7 des ersten Reviews). | Planner, in §7 unter „Was ging anders“ |

## 8. Offen vor der Closure

- V-1 vor dem Push, V-2 mit Antwort.
- Ausgang für `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot`: Nutzer.
- Läufe `ci` und `e2e` (PostgreSQL 17 und 18) am gepushten Stand lesen (Plan §5).
- Haken „Review durchgeführt“, Closure-Notiz mit Lerneintrag, Register, Paarungen.
- **Risiko 1 (Coverage):** Der Implementer misst vorher und nachher 84.20 % (übernommen); trägt den Ausgang *entfallen*, sofern `make gates` das am letzten Commit bestätigt.
- **Risiko 2 (verlorene Prüfung):** ist mit der ersten Fassung eingetreten (F-1) und im Slice behoben; an der Schlussfassung verliert die Matrix keinen Befund. Welcher der drei Ausgänge gilt, entscheidet der Planner; F-1 gehört in die Begründung.
