# Slice dcheck-modul-file-aktivieren: Größengrenze für Anweisungsdateien in `make docs-check`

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

**Bezug:** [`ADR-0072`](../../adr/0072-hostpaths-modul-aktiviert-ohne-ausnahme.md)
(Muster: Modul-Aktivierung per ADR),
[`ADR-0163`](../../adr/0163-schaerft-spec-040-provenance-marker-und-exempt-paths.md)
(Kante der Festlegung zu `make docs-check`); dazu die neue ADR aus Liefer-Punkt 1.
Keine `LH-*`-Anforderung ist berührt.

**Berührte Spec-Stellen:**
[`SPEC-040`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge).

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

**Ziel:** `make docs-check` meldet eine Anweisungsdatei, die über ihre Zeilen-
oder Byte-Grenze wächst.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **`implement-slice.md` verkleinern** —
  `slice-harness-implement-slice-aufteilen`; er geht voraus.
- **`AGENTS.md` oder `.harness/skills/reviewer.md` aufteilen** — ein anderer
  Vorgang. Die ADR entscheidet nur, ob und mit welcher Grenze sie im
  Geltungsbereich liegen.
- **Weitere Module** (`linelength`, `metrics`, `pinsync`, `reviews`) — je ein
  anderer Vorgang mit eigener ADR.
- **Code, Skripte und Doku unter `docs/`** — Bestand: die Grenze schützt, was ein
  Agentenlauf als Anweisung lädt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] **ADR (Liefer-Punkt 1), vor der Konfiguration.** Der Architect entscheidet
      Geltungsbereich und Grenzwerte (Vorlage in §3); `AGENTS.md` und
      `.harness/skills/reviewer.md` sind darin je ausdrücklich im Geltungsbereich
      oder begründet draußen. Die ADR ist `Accepted` und steht im ADR-Index.
- [ ] **Modul aktiv und als Wächter belegt (Liefer-Punkt 2).** `.d-check.yml` führt
      `file` in `modules:` und die Regeln der ADR; `make docs-check` endet am
      Bestand mit Exit 0. An einer Kopie im Scratchpad ist je Regel gesehen: Datei
      auf der Grenze grün, eine Zeile darüber rot (`file-lines-exceeded`), ein Byte
      über der Byte-Grenze rot (`file-bytes-exceeded`); dazu einmal ein Muster ohne
      Treffer rot (`file-no-match`). §7 trägt je Probe Befehl, gedruckte Zeile und
      Exit.
- [ ] **Vertrag nachgezogen (Liefer-Punkt 3).** `harness/sensors/docs-check.md`
      nennt die neue Klasse und ihre Grenzen,
      [`SPEC-040`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge)
      Modulzahl, Liste, Fläche, Grund-Codes und Randformen; die übrigen Träger aus
      dem Suchlauf in §3 sind nachgezogen.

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
| `docs/plan/adr/` (neue ADR, Index) | neu / update | Architect; `Schärft:`-Feld auf die Festlegung zu `make docs-check` |
| `.d-check.yml` (`modules:`, `file:`) | update | Aktivierung |
| `harness/sensors/docs-check.md` | update | Vertrag und Grenzen |
| `spec/pflichtenheft.md` §7 | update | Festlegung |
| `harness/README.md` §Sensors | update | Modul-Liste in der Zeile `make docs-check` |
| Testdateien | keine | der Beleg sind die Proben aus Liefer-Punkt 2 |

**Messwerte** (`wc -lc` an `e31ab671`; nach
`slice-harness-implement-slice-aufteilen` neu zu messen):

| Datei | Zeilen | Bytes |
|---|---|---|
| `AGENTS.md` | 799 | 47390 |
| `.harness/skills/reviewer.md` | 430 | 27818 |
| `.claude/commands/implement-slice.md` | 369 | 28044 |
| `harness/README.md` | 289 | 37152 |
| `harness/conventions.md` | 210 | 12515 |
| `.claude/commands/plan-welle.md` | 188 | 12922 |
| `.claude/commands/close-welle.md` | 131 | 10260 |
| `.harness/skills/closure-note-reviewer.md` | 100 | 4756 |
| `.harness/skills/nutzerdoku-schreiben.md` | 75 | 4391 |

Die Agenten-Dateien unter `.claude/agents/` haben 44 bis 71 Zeilen.

**Vorschlag des Planners an den Architect:**

| Geltungsbereich | `max-lines` | `max-bytes` | Grund |
|---|---|---|---|
| `.claude/commands/*.md`, `harness/implementer-pre-completion.md` | 300 | 20000 | nach der Aufteilung eingehalten; die ausgelagerte Datei gehört dazu, sonst wächst der Text dort weiter |
| `.claude/agents/*.md` | 100 | — | Zeiger-Dateien |
| `.harness/skills/*.md` ohne `reviewer.md` | 300 | 20000 | eingehalten |
| `.harness/skills/reviewer.md` | 450 | 30000 | im Geltungsbereich, knapp über dem Ist-Stand: der Bestand bleibt grün, weiteres Wachstum verlangt eine Entscheidung |
| `AGENTS.md` | 840 | 50000 | wie `reviewer.md`; die Datei lädt jeder Lauf, und ADRs zitieren ihre Abschnittsnummern, eine Aufteilung ist deshalb ein eigener Vorgang |

Begründet draußen: `harness/README.md` und `harness/conventions.md` (Indizes, sie
wachsen mit jedem Target und jeder Adaption) sowie die Verträge unter
`harness/sensors/` und `harness/targets/` (werden je Bedarf gelesen).

**Fragen an den Architect:**

1. Geltungsbereich und Werte wie vorgeschlagen? Alternative für `AGENTS.md` und
   `reviewer.md`: draußen, bis je ein eigener Slice sie aufteilt.
2. Ist das spätere Anheben einer Grenze eine Lockerung nach
   [`AGENTS.md`](../../../../AGENTS.md) §3.6? Vorschlag: ja, per ADR.

**Verhalten des Moduls** (vom Planner an einer Kopie von `e31ab671` mit v0.94.0
geprobt, Regeln wie im Vorschlag ohne die ausgelagerte Datei): Rot war allein
`implement-slice.md` (369 Zeilen, 28044 Bytes); `AGENTS.md` mit 841 Zeilen meldete
`file-lines-exceeded`. Für `reviewer.md` trägt die Skill-Regel `exempt-paths` und
eine zweite Regel die eigene Grenze. Das Modul liest unabhängig von `scan.ignore`,
also auch `.harness/skills/`, folgt aber keinem Symlink (`.claude/rules/`).

- **Isolierte Ziele:** `d-check.mk` schaltet `file` in den isolierten Zielen ab;
  das liefert `slice-gate-werkzeug-dcheck-v0-94-0`. Fehlt es, melden sie dessen
  Befunde mit.
- **Spec-Satz „Keine Regel zählt Zeilen“** gilt den `structure`-Regeln und bleibt
  wahr; der Implementer prüft, ob er neben dem neuen Modul noch eindeutig ist.
- **Fremder Träger:** `slice-spec-festlegungen-commit-baseline-gates` nennt in §1
  „alle acht Module“; ist er dann noch offen, wird die Zahl nachgezogen.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `e31ab671`; der Implementer ergänzt die `diff`-Zeilen:

```suchlauf
e31ab671 4 -n -E 'acht(en)? Module' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 4 -n -E 'hostpaths, tracked' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 0 -n -E 'file-lines-exceeded|max-lines' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-harness-implement-slice-aufteilen` und
`slice-gate-werkzeug-dcheck-v0-94-0` liegen in `done/`, und `in-progress/` trägt
keinen Slice (WIP-Limit 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die ADR verlangt, vor der
  Aktivierung eine weitere Datei aufzuteilen.
- `in-progress` → `open` (blockiert — Carveout?): die ADR lehnt die Grenze ab oder
  bleibt offen. Kein Carveout, das Modul bleibt aus.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, der Post-Push-Lauf `ci` ist gelesen und grün, und §7 trägt einen
Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Die Grenze verschiebt Text, statt ihn zu ordnen.** Wer sie erreicht, lagert in
  eine Datei außerhalb des Geltungsbereichs aus, und das Gate bleibt grün. —
  **Ausgang:** offen bis Closure.
- **Eine knappe Grenze an `AGENTS.md` oder `reviewer.md` hält eine nötige Regel
  auf.** Der erste neue Absatz kann eine ADR verlangen. — **Ausgang:** offen bis
  Closure.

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
nach d-check, Gate, Modul und Vertrag durchgesehen; Zähler ist die Zahl der Dateien
unter `evidence/`:

- [`BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger`](../observations/BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger/observation.md)
  — 3×, verkörpert; Liefer-Punkt 1 folgt der Regel.
- [`BEO-PGC/regel-weiter-als-ihr-sensor`](../observations/BEO-PGC/regel-weiter-als-ihr-sensor/observation.md)
  — 4×, teilweise verkörpert; der Vertrag nennt, was das Modul nicht deckt
  (Symlinks, Dateien außerhalb der Regeln).
- [`BEO-PGC/vertrag-doppelt-die-festlegung`](../observations/BEO-PGC/vertrag-doppelt-die-festlegung/observation.md)
  — 2×, offen; Fläche und Grund-Codes stehen nur im Pflichtenheft, der Vertrag
  verweist.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
