# Slice doc-trace-namens-slices-aus-done: Traceability-Matrix zählt abgeschlossene Slices mit Namens-Kennung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — es gibt keine Closure-Bedingung jenseits der DoD
dieses Slice, siehe Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht (Modul 6).

**Bezug:** [`ADR-0105`](../../adr/0105-ci-matrix-rtm-sichtbarkeit-por-001-002.md)
(Nachweis-Dimensionen der Matrix, unverändert),
[`MR-002`](../../../../harness/conventions/MR-002-slice-welle-kennungen-sind-namen.md)
(Slice-Kennungen sind Namen). Keine `LH-*`-Anforderung ändert sich.

**Berührte Spec-Stellen:** —

**Verantwortlich:** —

**Autor:** Planner-Agent, direkt beauftragt. **Datum:** 2026-12-24.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Die Requirements Traceability Matrix (RTM, `make doc-trace`,
`make doc-complete`) nennt je Anforderung auch die Slices mit Namens-Kennung, und
nur solche, die unter `docs/plan/planning/done/` liegen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Die d-check-Hebung** — `slice-gate-werkzeug-dcheck-v0-94-0`; er geht voraus und
  hält die alte Erkennung mit `trace.slices.file-pattern` fest. Dieser Slice löst
  den Schlüssel ab.
- **`make doc-trace` oder `make doc-complete` zum Gate machen** — ein anderer
  Vorgang; die Matrix bleibt ein Bericht.
- **`trace.coverage`** — Bestand: E2E, Bench, CI-Matrix und SDK-E2E bleiben, wie
  sie sind.
- **Archiv-Stubs um Kennungen ergänzen** — Bestand; ihre Form legt die Baseline
  fest.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] **Konfiguration (Liefer-Punkt 1).** `.d-check.yml` trägt
      `trace.slices.dir: docs/plan/planning/done` an Stelle von
      `trace.slices.file-pattern`; `make doc-trace` und `make doc-complete` enden
      mit Exit 0.
- [ ] **Beleg (Liefer-Punkt 2).** §7 trägt vorher und nachher die Zahl der
      genannten Slices und der Waisen, mit und ohne `trace.coverage`. An einer Kopie
      im Scratchpad ist gesehen: Eine Probe-Anforderung, die nur ein Plan in `open/`
      nennt, bleibt `WAISE` und `make doc-complete` endet mit Exit ≠ 0; nennt sie
      ein Plan in `done/`, ist sie `ok`.
- [ ] **Träger (Liefer-Punkt 3).** `harness/targets/doc-trace.md` und der Kommentar
      in `.d-check.yml` sagen, welche Slices zählen und was das nicht sagt
      (Grenzen in §3); der Satz zur Ziffern-Kennung ist ersetzt.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [ ] `make gates` grün (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9).
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — von der Slice-Closure selbst, nach dem `git mv`: die Roadmap führt unter *Offene Wellen* keine Welle.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `.d-check.yml` (`trace.slices`) | update | `dir` ersetzt `file-pattern` |
| `harness/targets/doc-trace.md` | update | welche Slices zählen, Grenzen |
| `harness/sensors/docs-check.md` §Grenze Punkt 10 | prüfen | nennt die Schlüssel des `trace:`-Blocks |
| Testdateien | keine | der Beleg ist die Probe aus Liefer-Punkt 2 |

```yaml
trace:
  slices:
    dir: docs/plan/planning/done
```

**Messungen des Planners** (Kopie von `e31ab671`, v0.94.0, mit dem bestehenden
`trace.coverage`, wo nicht anders gesagt):

| Erkennung | genannte Slices | Waisen | Waisen ohne `trace.coverage` |
|---|---|---|---|
| heutiger Stand (`file-pattern`) | 6 | 0 | 63 |
| Default von v0.94.0 | 122 | 0 | 25 |
| `dir: docs/plan/planning/done` | 120 | 0 | 25 |

- **Probe:** Mit `dir` bleibt die nur in `open/` genannte Probe-Anforderung
  `WAISE`, und `--require-complete` endet mit Exit 1. Mit dem Default von v0.94.0
  ist sie `ok`.
- **Differenz 122 zu 120:** `slice-pin-digests-aktualisieren-2026-12` und
  `slice-pin-hebung-d-migrate-v1-18-1`, beide nicht abgeschlossen.
- **Unterverzeichnisse von `done/`:** Der Scan ist rekursiv; eine Probe-Kennung in
  einem Stub unter `altbestand/` zählte. Von den 101 `slice-*.md` dort nennt aber
  keiner eine Anforderung (`LH-FA` oder `LH-QA`), alle 120 genannten Slices liegen
  flach in `done/`.

**Grenzen, die der Vertrag nennt:**

- Ein archivierter Slice verliert seinen Beitrag, weil der Stub keine Anforderung
  nennt. Die Spalte *Slices* kann nach einer Archivierung kürzer werden.
- Eine Nennung ist kein Nachweis: Auch ein Slice, der die Anforderung nur erwähnt
  oder ohne Lieferung nach `done/` ging, zählt.

**ADR-Lage:** Keine `Accepted` ADR legt fest, welche Slices die Matrix liest
(`git grep` nach `RTM`, `doc-trace` und `trace` über `docs/plan/adr/` und `spec/`);
`ADR-0105` entscheidet nur Einträge in `trace.coverage`. Eine Architect-Frage
entsteht daraus nicht.

- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `e31ab671`; der Implementer ergänzt den Stand nach der d-check-Hebung und die
  `diff`-Zeilen:

```suchlauf
e31ab671 0 -n -E 'file-pattern|trace\.slices' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 29 -n -E -e 'doc-trace|--trace' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 17 -n -E 'Waise' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-gate-werkzeug-dcheck-v0-94-0` liegt in
`done/`, und `in-progress/` trägt keinen Slice (WIP-Limit 1). Vorgesehen ist er
nach `slice-pin-hebung-d-migrate-v1-18-1`.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Umstellung verlangt
  Änderungen an Plänen in `done/`.
- `in-progress` → `open` (blockiert — Carveout?): die Nachmessung zeigt Waisen, die
  es mit der alten Erkennung nicht gibt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` und `make doc-complete` enden am Stand
der Closure mit Exit 0, und §7 trägt einen Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Eine Archivierung macht eine Anforderung zur Waise.** Betroffen sind
  Anforderungen ohne Eintrag in `trace.coverage` und ohne ADR, deren einziger
  Nachweis ein archivierter Slice ist. Gemessen: Ohne jeden Slice wären 8 der 84
  Anforderungen `WAISE`. — **Ausgang:** offen bis Closure.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

Der Implementer trägt hier seine Belege ein (je Lauf Befehl, Exit-Code,
gedruckte Zeile). Die Closure ergänzt: Was hat funktioniert · Was ging anders
als geplant · Steering-Loop-Eintrag · Beobachtungs-Register · Folge-Slices ·
Risiken aus §6 · Drei Paarungen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** berührt ist allein die
Default-Sub-Area `*` (`PGC`), die einzige, die
[`harness/conventions.md`](../../../../harness/conventions.md) §Modus-Deklaration
führt; eine feinere Teilung braucht der Slice nicht.

**Vorgelagert — offene Beobachtungen sichten:** Register am Stand `e31ab671`
nach RTM, Trace, Nachweis und Pfad durchgesehen; Zähler ist die Zahl der Dateien
unter `evidence/`:

- [`BEO-PGC/anforderung-ohne-erkennbaren-nachweis`](../observations/BEO-PGC/anforderung-ohne-erkennbaren-nachweis/observation.md)
  — 1×, offen; der Slice macht mehr Slices als Nachweis sichtbar.
- [`BEO-PGC/konfigurierter-pfad-ohne-umbenennungs-schutz`](../observations/BEO-PGC/konfigurierter-pfad-ohne-umbenennungs-schutz/observation.md)
  — 1×, offen; `trace.slices.dir` ist ein weiterer solcher Pfad. Gemessen: Ein
  nicht vorhandenes Verzeichnis meldet die Matrix nicht (Exit 0, 8 Waisen, Spalte
  *Slices* leer); der Vertrag nennt das als Grenze.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
