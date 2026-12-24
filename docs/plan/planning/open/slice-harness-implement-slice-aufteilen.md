# Slice harness-implement-slice-aufteilen: Pre-completion-Schritte aus `implement-slice.md` auslagern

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

**Bezug:** [`ADR-0083`](../../adr/0083-herkunft-von-aussagen-in-traegern.md) und
[`ADR-0143`](../../adr/0143-handbuch-public-doc-check-gate-kennungsfreie-nutzerdoku.md)
(beide nennen Schritte der Datei beim Namen). Keine `LH-*`-Anforderung ist
berührt.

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

**Ausgangslage** (gemessen mit `wc -lc` an `e31ab671`):
`.claude/commands/implement-slice.md` hat 369 Zeilen und 28044 Bytes. Der Block
der Schritte 17 bis 20 (Zeilen 122 bis 282) trägt davon 161 Zeilen und 13348
Bytes.

**Ziel:** Die Schritte 17 bis 20 stehen in einer eigenen Datei, auf die
`implement-slice.md` verweist, und jede Regel des heutigen Textes hat danach
genau einen Ort.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Eine Regel streichen, zusammenziehen oder umformulieren** — Textkürzung ist
  nicht der Weg; der Slice verschiebt. Fällt eine Regel als überholt auf, wird sie
  gemeldet.
- **Die Größengrenze selbst** — `slice-dcheck-modul-file-aktivieren`.
- **Die Closure-Schritte 24 und 25** (Zeilen 311 bis 369, 59 Zeilen) — Bestand:
  sie gehören der Planner-Rolle, und die Datei liegt auch mit ihnen unter der
  vorgeschlagenen Grenze.
- **`.harness/skills/reviewer.md` und `AGENTS.md`** — ein anderer Vorgang; ob sie
  eine Grenze bekommen, entscheidet die ADR im Folge-Slice.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] **Auslagerung mit Zuordnung (Liefer-Punkt 1).** Die Schritte 17 bis 20
      stehen in der neuen Datei; im Rumpf bleibt je Schritt die Nummer, sein Titel
      und der Verweis. §7 trägt die Zuordnung alt → neu: eine Zeile je Schritt und
      je fett gesetzter Regel darin, mit altem Zeilenbereich, neuem Ort und
      „wörtlich“, „Pfad angepasst“ oder „nur Verweis“. Der Vergleichsbefehl aus §3
      ist gelaufen, und jede von ihm gedruckte Zeile ist einer Zeile der Zuordnung
      zugeordnet.
- [ ] **Doppeltes nur noch als Verweis (Liefer-Punkt 2).** Was ein Sensor-Vertrag
      oder Skill schon trägt, steht in der neuen Datei nur als Aufruf und Verweis.
      Je Zeile „nur Verweis“ nennt die Zuordnung die Stelle im Ziel, die die Regel
      trägt; trägt das Ziel sie nicht vollständig, bleibt der Text stehen.
- [ ] **Der Implementer liest die Datei (Liefer-Punkt 3).** `implement-slice.md`
      verlangt vor Schritt 17, die neue Datei zu lesen;
      `.claude/agents/implementer.md` und `harness/README.md` §Guides nennen sie.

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
| `harness/implementer-pre-completion.md` | neu | Schritte 17 bis 20 mit unveränderten Nummern |
| `.claude/commands/implement-slice.md` | update | je Schritt Nummer, Titel, Verweis |
| `.claude/agents/implementer.md` | update | nennt die Datei der Checkliste |
| `harness/README.md` §Guides | update | eine Zeile für die neue Datei |
| Testdateien | keine | der Beleg ist die Zuordnung mit dem Vergleichsbefehl |

- **Ort:** `harness/`, weil d-check die Datei dort liest (`scan.ignore` nimmt
  `.harness/**` aus) und eine Datei unter `.claude/commands/` ein eigener Befehl
  würde. Unter `.harness/skills/` widerspräche sie Baseline-Regelwerk
  `modul-08-agentenrollen.md` §Welche Rolle braucht welche Artefaktklasse (der
  Implementer läuft über Briefing und Ablauf). Relative Links verlieren eine
  Ebene; nackte Kennungen und gebrochene Links meldet `make docs-check`.
- **Schrittnummern bleiben.** Verweise der Form „`implement-slice.md` Schritt 17“
  stehen auch in `Accepted` ADRs. Sie treffen weiter auf die Nummer im Rumpf und von
  dort auf die neue Datei; kein Träger wird umgeschrieben, solange er nur die
  Nummer nennt. Zitiert einer Wortlaut oder Abschnittsnamen, prüft der Implementer
  den Treffer.
- **Kandidaten für „nur Verweis“:** Schritt 18 „Suchlauf nachmessen“
  (`harness/sensors/suchlauf-nachmessen.md`) und „Format“
  (`harness/sensors/fmt-check.md`), Schritt 20 „Herkunft als ein Feld“
  (`harness/sensors/kommentar-kennungen.md`), Schritt 17
  „Handbuch-Versionshistorie“ (`.harness/skills/nutzerdoku-schreiben.md`).
- **Vergleichsbefehl:** druckt jede alte Zeile, die nicht wörtlich in der neuen
  Datei steht (Stand: der Parent des Slice, falls sich die Datei bis dahin ändert):

```text
git show e31ab671:.claude/commands/implement-slice.md | sed -n 122,282p | grep -vxFf harness/implementer-pre-completion.md
```

- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `e31ab671`; der Implementer ergänzt die `diff`-Zeilen:

```suchlauf
e31ab671 18 -n -E 'implement-slice' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 27 -n -E 'Schritte? 1[7-9]|Schritt 2[0-5]' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 3 -n -E 'Pre-completion' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen Slice (WIP-Limit
1). Vorgesehen ist er nach `slice-doc-trace-namens-slices-aus-done`; fachlich hängt
er von keinem anderen Slice ab.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Zuordnung ist nicht
  in einer Review-Sitzung prüfbar.
- `in-progress` → `open` (blockiert — Carveout?): der Ort der neuen Datei wird
  bestritten und wartet auf ein Verdikt des Architect.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, der Review-Report bestätigt die Zuordnung gegen den alten Text, und §7
trägt einen Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Ein Implementer überspringt die ausgelagerte Datei.** Kein Sensor liest, ob
  sie geladen wurde; auffallen würde es an fehlenden Belegen im Bericht des
  nächsten Slice. — **Ausgang:** offen bis Closure.
- **Ein Verweis ersetzt eine Regel, die das Ziel enger fasst.** Der
  Vergleichsbefehl zeigt die fehlende Zeile, nicht den fehlenden Sinn; den prüft der
  Reviewer. — **Ausgang:** offen bis Closure.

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
nach Rollen-Auftrag, Skill, Vertrag und Nachzug durchgesehen; Zähler ist die Zahl
der Dateien unter `evidence/`:

- [`BEO-PGC/vertrag-doppelt-die-festlegung`](../observations/BEO-PGC/vertrag-doppelt-die-festlegung/observation.md)
  — 2×, offen; Liefer-Punkt 2 baut dieselbe Art Doppelung ab. Tritt sie hier neu
  auf, ist die Schwelle erreicht.
- [`BEO-PGC/rollen-auftrag-enger-als-skill`](../observations/BEO-PGC/rollen-auftrag-enger-als-skill/observation.md)
  — 1×, offen; deshalb nennt auch die Agenten-Datei die neue Datei.
- [`BEO-PGC/nachzug-laesst-ueberholten-text-stehen`](../observations/BEO-PGC/nachzug-laesst-ueberholten-text-stehen/observation.md)
  — 27×, verkörpert in [`AGENTS.md`](../../../../AGENTS.md) §3.13; der Suchlauf in
  §3 folgt der Regel.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
