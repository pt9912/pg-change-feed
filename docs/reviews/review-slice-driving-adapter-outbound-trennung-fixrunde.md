# Review-Report: slice-driving-adapter-outbound-trennung, Fixrunde — 2026-12-24

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier). Dazu Design: [`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md) und die Änderung der Architektur-Sicht.

**Gegenstand:** Diff `a20f18f4..56522a79` (4 Commits, nicht gepusht): `0ea29659` (ADR, Index, Sicht, Verdikt), `319d32f6` (Berichtigung des Verdikts), `d7bc6495` (Konfiguration, Vertrag, Kommentare), `56522a79` (Slice-Plan)

**Skill:** `.harness/skills/reviewer.md` @ 56522a79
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

- Slice-Plan `slice-driving-adapter-outbound-trennung` (Stand `56522a79`)
- [`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md), [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md), [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md), [`ADR-0057`](../plan/adr/0057-http-grpc-api.md)
- Verdikt `architect-verdict-adr-0166-schlussfassung`
- voriger Lauf: `review-slice-driving-adapter-outbound-trennung` (F-1 bis F-9)
- [`AGENTS.md`](../../AGENTS.md) §3, §4; [`spec/architecture.md`](../../spec/architecture.md) §2
- Keine `LH-*`-ID berührt

## Eigene Messungen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort (`--network none`, read-only), auf Kopien im Scratchpad aus `git archive 56522a79`. „Alt“ ist `.a-check.yml` aus `65ac11a0`, „erste Fassung“ die aus `36640355`, „neu“ die aus `56522a79`. Exit-Codes direkt gelesen.

**Matrix:** 40 Verzeichnisse importieren je die 39 anderen und `pgx` und rufen `time.Now`, `time.Since` und `time.Until` auf. Neu gegenüber dem ersten Lauf: `internal` und `internal/application` selbst, `internal/util`, ein tiefer liegendes Paket, `internal/adapters` selbst mit zwei Paketen darunter und einem Unterpaket, `port` selbst, je ein neues Paket unter `port/inbound` und `port/outbound`, `driving` und `driven` selbst, `internal/bootstrap`, `cmd`, `test/integration`.

| Konfiguration | Dateien mit Befund | alt rot, hier grün |
|---|---|---|
| alt | 839 | — |
| erste Fassung | 785 | 142 |
| neu | 1125 | **0** |

Aus Domain, Ports, Use Cases, Adaptern, `gen`, `tools` und `examples` ist jeder Import eines Pakets ohne eigene Schicht und jeder Import von `internal/bootstrap` rot.

| Einzelprobe, neu | Ergebnis |
|---|---|
| Bestand | `gesamt: 0 Befund(e)`, Exit 0 |
| `internal/adapters/pgutil` in `usecase/capture` und in `driving/http`; `internal/util` in `domain/model` | je 1 Befund, Exit 1 |
| Alias auf `SchemaStorePort` in `port/inbound` | 1 Befund, Exit 1 |
| ohne Kante `stream` → `outbound`; ohne Kante `driven` → `inbound` | 3 Befunde; 1 Befund in `administrationrequest_test.go` |
| ohne Zeile `inbound` im Wanduhr-Verbot; ohne Schicht `adapters` (`util` → `pgutil`) | je Exit 0, wie die ADR es nennt |
| `time.Now()` in `internal/application/helper` | Exit 0 **ohne Hinweis**; alt und erste Fassung: Exit 0 mit Abdeckungs-Hinweis (N-1) |
| neues Paket `cmd/teil`, importiert aus `domain/model` | Exit 0 (N-3) |

**Weitere Läufe:** `make gates` am Stand `56522a79` Exit 0 · `make suchlauf-nachmessen`: `21 Zeilen stimmen` · `make kommentar-kennungen DIFF=65ac11a0` Exit 0, kein Kandidat · `.a-check.yml` ist gleich dem Block im Verdikt (`diff` ohne Ausgabe).

## Antworten auf den ersten Lauf

| Befund | Stand |
|---|---|
| F-1 | geschlossen — kein Verlust in der erweiterten Matrix |
| F-2 | geschlossen — `ADR-0167` nennt drei Befunde und dieselben Dateien wie die Messung |
| F-3 | geschlossen — `replication` und Driven Adapter erreichen `gen/**` |
| F-4 | geschlossen für Inbound Ports; der Weg über andere Pakete unter `port/` steht als Grenze im Vertrag |
| F-5 | geschlossen — zwei Blöcke mit je einer Kennung |
| F-6 | geschlossen — Kopfkommentare stimmen mit den Importen überein |
| F-7 | geschlossen — der Absatz folgt `observeRelation`, `gen/` steht in der Tabelle |

---

## Findings

Nur neue Punkte.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | Das Wanduhr-Verbot gilt nach `ADR-0165` für ganz `internal/application/**`. Ein Paket dort außerhalb von `port/` und `usecase/` darf `time.Now()` rufen, Exit 0. Bisher nannte der Lauf die Datei wenigstens als ungeprüft; durch die Auffangschicht `internal` entfällt dieser Hinweis. Weder `ADR-0167` noch der Vertrag nennt das. Heute liegt dort keine Go-Datei, und ein solches Paket kann keine Schicht importieren und von keiner importiert werden, außer von der Composition Root. | `ADR-0165` Entscheidung 1; `AGENTS.md` §4, zweite Regel | `.a-check.yml` · `internal: ["internal/**"]` | nein — Nachfahren der Probe | Messwerkzeug-Grenze unbenannt |
| N-2 | LOW | `ADR-0057` Teilfrage 4 sagt weiter, der HTTP-Adapter importiere ausschließlich Inbound Ports und Domain-Typen. Der Adapter importiert auch `logport`, `apiauth` und `apifault`, erlaubt durch `ADR-0166`. Weder `ADR-0166` noch `ADR-0167` nennt `ADR-0057` als teilweise abgelöst, und vier Handler-Kommentare verweisen auf genau diese Teilfrage. | `AGENTS.md` §3.5 | `docs/plan/adr/0057-http-grpc-api.md` · „Der Adapter importiert ausschließlich Inbound Ports“ | nein | Teilablösung unvollständig benannt |
| N-3 | INFO | Ein Import eines Pakets unter `cmd/` oder `test/integration/` bleibt aus jeder Schicht ungemeldet, wie schon vorher. Der Vertrag nennt für die Composition Root nur die Freistellung ihrer eigenen Dateien. Heute gibt es dort kein importierbares Paket (`package main` und Testdateien). | Maintainability | `harness/sensors/a-check.md` · „Dateien unter `composition_root` sind von diesen Regeln ausgenommen“ | nein | Messwerkzeug-Grenze unbenannt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `ADR-0167` gegen §3.5 | geprüft, ohne Befund außer N-2 — nur ein Commit berührt die Datei; `ADR-0166` ist unverändert, die abgelösten Teile sind einzeln genannt, der Index stimmt |
| `ADR-0167` gegen §3.6 | geprüft, ohne Befund außer N-1 — gegenüber dem Stand vor dem Slice geht kein Befund verloren, die Regeln werden enger |
| `ADR-0167` gegen §3.12 | geprüft, ohne Befund — jede Aussage der Fitness-Tabelle an mindestens einem Fall bestätigt; Rechnung der 957 Dateien stimmt. Die Zahlen 447 und 558 sind übernommen: das Verdikt nennt nicht alle 29 Verzeichnisse |
| `harness/sensors/a-check.md` | geprüft, ohne Befund außer N-1, N-3 — die neuen Sätze in §Vertrag samt Regelnamen und die zwei neuen Grenzen halten in der Matrix |
| `.a-check.yml` | geprüft, ohne Befund außer N-1 — die neuen Kommentare stimmen; `port/inbound` importiert außerhalb der Tests von `postgresstorage` kein Driven Adapter |
| Kommentare in den sechs Go-Dateien | geprüft, ohne Befund außer N-2 — gegen die Importlisten von `http` und `grpc` gelesen; in Go ändern sich nur Kommentare |
| `spec/architecture.md` §2 | geprüft, ohne Befund — Lesen, Nachtragen, Erweitern und Fehlerfall wie in `observeRelation`; keine ADR, kein Slice, kein Datum im Text (§3.4) |
| Slice-Plan, Commit-Schnitt | geprüft, ohne Befund — Texte gleich dem Verdikt, Suchlauf stimmt; je Message eine `ADR-*`-Kennung, keine `SPEC-*`/`ARC-*` im Betreff |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Messwerkzeug-Grenze unbenannt · Teilablösung unvollständig benannt

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-7 sind beantwortet, und die Prüfung ist enger als vor dem Slice.

**Übergabe:** Keine Fixrunde nötig. N-1 und N-2 gehen an den Architect; N-1 braucht vor der Closure eine Antwort, weil die Form jetzt bekannt ist. N-3 braucht keine Aktion. Die DoD-Zeile „Review durchgeführt“ hat dieser Lauf nicht abgehakt: sein Auftrag umfasst nur den Report. Der Planner zieht sie nach. DoD und Spec prüft der Verifier.
