# Review-Report: slice-acheck-wanduhr-verbot — 2026-12-24

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier)

**Gegenstand:** Diff `6acbb357..8d94608d` (4 Commits, nicht gepusht): `20f515ae` (Verdikt zu §Grenze Punkt 3), `d5e8ef93` (Regel in `AGENTS.md` §4, `state.md`, Verdikt), `6a948cb0` (Konfiguration, Vertrag, Index), `8d94608d` (Belege im Plan)

**Skill:** `.harness/skills/reviewer.md` @ 8d94608d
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

- Slice-Plan `slice-acheck-wanduhr-verbot` (Stand `8d94608d`)
- [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md), [`ADR-0040`](../plan/adr/0040-clockport.md), [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md), [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md)
- Verdikte `architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen`, `architect-verdict-acheck-grenze-punkt-3`, `architect-verdict-messwerkzeug-grenze-unbenannt-fail-open`
- [`AGENTS.md`](../../AGENTS.md) §3, §4; Register-Eintrag `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open` mit seinen drei Belegen
- voriger Report am gleichen Modul: `review-slice-gate-werkzeug-acheck-v0-26-0`
- Keine `LH-*`-ID berührt (Harness-Werkzeug)

## Eigene Messungen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort (`--network none`, read-only), je Fall eine eigene Kopie im Scratchpad: `go.mod`, `.a-check.yml`, `internal`, `cmd`, `test/integration`, `gen`, `tools`, `examples` aus `git archive 8d94608d`; `.a-check.yml` der Kopie gleich dem Commit (`cmp` Exit 0). 57 Läufe, Exit-Codes direkt gelesen. Der unveränderte Baum: `gesamt: 0 Befund(e)`, Exit 0.

**Gemeldet** (je Exit 1):

| Eingebaut | Ort | Regel |
|---|---|---|
| Import von `time`: normal, mit Alias, als Punkt-Import | `domain/model`, `domain/errors`, `domain/messagecode` (je eine Form) | `forbidden-construct` |
| `time` hinter `;`; Literal `"time"` ohne Import; Testdatei mit Import | `domain/model` | `forbidden-construct` |
| `time.Now`, `time.Since`, `time.Until` als Aufruf | `port/outbound`, `port/inbound` | `port-impurity`, je drei Befunde |
| dieselben Aufrufe | `usecase/capture` (drei), `usecase/exportmetrics` (`time.Now`) | `forbidden-construct` |
| `time.Now()` in einer Testdatei; bei Rohstring-Import von `time`; vor einem Kommentar am Zeilenende | `usecase/capture` | `forbidden-construct` |
| Literal mit `time.Now` (einfach, Rohstring, mehrzeilig); mit `time.Until` | `usecase/capture`; `port/outbound` | `forbidden-construct`; `port-impurity` |
| Domain → Port, → `gen`, → `tools`; Port → Use Case, → `gen`; Use Case → `gen`; `tools/harness` → Domain | je Ort | `wrong-direction` |
| Port → Adapter; Use Case → Adapter (auch mit Alias) | `port/outbound`; `usecase/capture` | `port-impurity`; `app-impurity` |
| `driving/http` → `driven/systemclock`; `driven/natsstream` → `driving/grpc` | je Ort | `lateral-adapter` |

**Nicht gemeldet** (je Exit 0):

| Eingebaut | Ort | Im Vertrag |
|---|---|---|
| `pgx` | Domain, Port, Use Case | §Grenze 3 |
| Adapter derselben Seite | `driving/http` → `driving/grpc`, `driven/natsstream` → `driven/systemclock` | §Grenze 3 |
| `driven/systemclock` → `port/inbound`; `internal/bootstrap` | Driven Adapter; Domain, Use Case | §Grenze 3 |
| andere Schicht als Rohstring; hinter `;` | Domain; Use Case | §Grenze 3 |
| `time` als Rohstring | Domain | §Grenze 3 |
| `Now` über Alias, über Punkt-Import | Use Case, beide Ports (je eine Form) | §Grenze 3 |
| `time.Now()` und Adapter-Import | `internal/bootstrap`, `cmd` | §Vertrag, `composition_root` |
| `time.Now()` | `internal/application` direkt, neues Paket daneben | §Grenze 1; der Lauf nennt die Datei im Abdeckungs-Hinweis (siehe F-3) |
| `time.` und `Now()` auf zwei Zeilen | Use Case | **nein** (siehe F-1) |
| `time.After`, `5 * time.Minute`; Kommentar mit `time.Now()`; Kommentar mit `"time"` | Use Case; Use Case; Domain | erlaubt bzw. kein Verstoß |

**Weitere Läufe:** `make suchlauf-nachmessen` auf dem Plan: Exit 0, `10 Zeilen stimmen`. §Grenze Punkt 3 im Vertrag gegen den Text des Verdikts: `cmp` Exit 0.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Ein Aufruf, dessen Selektor umbricht (`time.` am Zeilenende, `Now()` in der nächsten Zeile), bleibt im Use Case ungemeldet: `gesamt: 0 Befund(e)`, Exit 0. Die Aufzählung in §Grenze Punkt 3 nennt für Ports und Use Cases nur Alias und Punkt-Import. Die Form ist gültiges Go, aber konstruiert. Mit diesem Lauf ist sie bekannt, und die neue Regel in `AGENTS.md` §4 verlangt dann Meldung oder Grenze. | `AGENTS.md` §4, zweite Regel | `harness/sensors/a-check.md` · „Wanduhr-Aufruf über einen Alias oder Punkt-Import von `time`“ | nein — kein Gate; Nachfahren der Probe | Messwerkzeug-Grenze unbenannt |
| F-2 | INFO | Das Muster trifft auch Teilwörter: `x.uptime.Now()` im Use Case wird als `time.Now` gemeldet, Exit 1, ohne dass die Datei `time` importiert. Der Vertrag nennt als Fehlalarm nur Zeichenketten-Literale. Der Fehlalarm ist laut, und im Bestand gibt es keinen. | Maintainability | `harness/sensors/a-check.md` · „Umgekehrt meldet das Wanduhr-Verbot auch“ | nein | Fehlalarm-Form unbenannt |
| F-3 | INFO | [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) Entscheidung 1 gilt für `internal/application/**`; die Globs decken `port/**` und `usecase/**`. Ein Paket daneben ist ohne Schicht, `time.Now()` dort endet mit Exit 0 und Abdeckungs-Hinweis. §Grenze Punkt 1 deckt das, heute liegt dort keine Go-Datei. | `ADR-0165` | `.a-check.yml` · `app: ["time.Now", "time.Since", "time.Until"]` | nein — Hinweis ohne Exit-Wechsel | Regel weiter als ihr Sensor |
| F-4 | INFO | Die in §4 benannte Bedingung für `in-progress` → `open` (eine Probe widerspricht einem Text des Architect) trat ein; die Arbeit lief ohne Move weiter. §7 nennt das und beruft sich auf den Auftraggeber (übernommen, nicht prüfbar). Der Inhalt ging wie vorgeschrieben an den Architect. | Baseline `v6.16.0` · `regelwerk/modul-05-planning-harness.md` §Trigger je Lifecycle-Übergang | Slice-Plan §7 · „lief ohne Move nach `open/` weiter“ | nein | Rückführung ohne Move |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.a-check.yml` | geprüft, ohne Befund außer F-3 — Block wortgleich mit `ADR-0165` Entscheidung 2; der Kommentar ist wahr, trägt eine Kennung und die Klasse Grenze |
| `harness/sensors/a-check.md` | geprüft, ohne Befund außer F-1, F-2 — jede Aussage in §Vertrag und §Grenze Punkt 3 an mindestens einem Fall nachgefahren, keine widerlegt; die drei entfallenen Regelnamen kommen im Vertrag nicht mehr vor |
| `harness/README.md` | geprüft, ohne Befund — Zeile wie im Verdikt, Link auf `ADR-0165` gesetzt |
| `AGENTS.md` §4 | geprüft, ohne Befund — widerspricht weder §3.12 noch der ersten Regel; trägt „Permanent“ und Herkunfts-Anker; das Verdikt benennt, was sie an den drei Fällen nicht verhindert. Der Slice hält sie für seine Texte ein: §7 trägt je Aussage einen Lauf |
| `state.md` des Register-Eintrags | geprüft, ohne Befund — Ausgang aus der geschlossenen Menge, Zielort und Anker lösen auf, Zähler 3× gleich drei Dateien in `evidence/`, keine Chronik; `observation.md` unverändert |
| `docs/reviews/` (zwei Verdikte) | geprüft, ohne Befund — die Messtabelle zu `;`, Rohstring, Punkt-Import und Literalen in Stichproben bestätigt; Aussagen über die drei Belege stimmen mit `evidence/` überein |
| Slice-Plan §3, §7 | geprüft, ohne Befund außer F-4 — Stichproben beider Tabellen stimmen in Regel, Exit und Zahl; Texte gleich dem Verdikt |
| Suchlauf (`AGENTS.md` §3.13) | geprüft, ohne Befund — breiter gesucht nach `ClockPort`, `Wanduhr`, `ADR-0040`, `time.Now`; kein weiterer Träger, der das Verbot als ungeprüft beschreibt. Der ADR-Index führt die Teilablösung |
| Entscheidungen (§3.5, §3.6) | geprüft, ohne Befund — keine `Accepted`-ADR im Diff, keine Lockerung; die Erweiterung trägt `ADR-0165` |
| Commit-Schnitt | geprüft, ohne Befund — je Message eine `ADR-*`-Kennung, keine `SPEC-*`/`ARC-*` im Betreff; kein `git mv` mit Inhalt gemischt |
| Hard Rules §3.1, §3.7, §3.11 | geprüft, ohne Befund — kein Skript, keine Umleitungs-Spur, kein host-lokaler Pfad im Diff |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Messwerkzeug-Grenze unbenannt · Fehlalarm-Form unbenannt · Regel weiter als ihr Sensor · Rückführung ohne Move

## Verdikt

**Merge-blockierend:** nein. Das Verbot greift in Domain, Ports und Use Cases, und jede nachgefahrene Aussage des Vertrags hält.

**Übergabe:** Keine Fixrunde nötig. F-1 und F-2 gehen an den Architect, weil der Text von §Grenze Punkt 3 aus seinem Verdikt stammt; F-1 braucht vor der Closure eine Antwort. F-3 und F-4 gehen an den Planner. Die DoD-Zeile „Review durchgeführt“ hat dieser Lauf nicht abgehakt: sein Auftrag erlaubt nur den Report. Der Planner zieht sie nach. DoD und Spec prüft der Verifier.
