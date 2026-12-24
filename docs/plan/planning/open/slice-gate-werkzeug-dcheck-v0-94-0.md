# Slice gate-werkzeug-dcheck-v0-94-0: d-check von v0.86.1 auf v0.94.0 heben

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

**Bezug:** [`ADR-0051`](../../adr/0051-cicd-pipeline-github-actions.md)
Entscheidung 7 (P7) und
[`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Pin-Form),
[`ADR-0163`](../../adr/0163-schaerft-spec-040-provenance-marker-und-exempt-paths.md)
(Kante der Festlegung zu `make docs-check` samt Quell-ADRs),
[`ADR-0162`](../../adr/0162-schaerft-spec-038-039-und-umzug-aufgeloester-mr-eintraege.md)
(`make doc-immutable`),
[`ADR-0045`](../../adr/0045-commit-traceability-standing-gate.md)
(`make commit-traceability`). Keine `LH-*`-Anforderung ist berührt.

**Berührte Spec-Stellen:**
[`SPEC-040`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge) ·
[`SPEC-039`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge)
— beide nur gehalten.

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

**Ausgangslage (vom Planner am 2026-12-24 an Klonen von `e31ab671` gemessen,
beide Digests auf der Kommandozeile):** Alle vierzehn Ziele aus `d-check.mk`
enden mit altem und neuem Stand mit demselben Exit; `make docs-check` meldet
beide Male `1871 Datei(en) geprüft, 0 Befund(e)`. Verschieden sind zwei
Ausgaben, die von `make doc-usage` (Option `-version`) und die der Requirements
Traceability Matrix (RTM, `make doc-trace`, `make doc-complete`). Einzelheiten
in §3.

**Ziel:** Alle d-check-Ziele laufen mit v0.94.0, und je übersprungener Version
ist belegt, dass sich nicht ändert, was sie melden oder durchlassen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ein Modul aktivieren** (`file`, `linelength`, `metrics`, `pinsync`,
  `reviews`) oder einen opt-in-Schlüssel setzen, der eine Prüfung erweitert oder
  lockert (`hostpaths.variables`, `vcs.follow-renames`) — ein anderer Vorgang,
  der je eine eigene ADR braucht (Muster
  [`ADR-0072`](../../adr/0072-hostpaths-modul-aktiviert-ohne-ausnahme.md)).
- **Eine Zeilen- oder Größengrenze für `.claude/commands/implement-slice.md`**
  — `slice-dcheck-modul-file-aktivieren`, nach der Auslagerung in
  `slice-harness-implement-slice-aufteilen`. Dieser Slice liefert dafür nur das
  `--disable file` der isolierten Ziele.
- **Die RTM auf Slices mit Namens-Kennung umstellen** —
  `slice-doc-trace-namens-slices-aus-done`: er ändert, was als Deckung einer
  Anforderung gilt. Dieser Slice hält die heutige Erkennung fest (Liefer-Punkt 2).
- **`make doc-manual`** aus `--print-mk` übernehmen — Bequemlichkeit ohne
  Bedarf; der Aufruf `--manual` geht auch ohne Ziel.
- **Jede Veröffentlichung** — sie braucht eine eigene Nutzerfreigabe.
- **Alte Werte in `Accepted` ADRs, `docs/reviews/`, `done/` und
  `observations/`** — Bestand, er nennt den Stand seiner Messung
  ([`AGENTS.md`](../../../../AGENTS.md) §3.5).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] **Reichweite je Version (Liefer-Punkt 1), vor dem Pin-Commit.** Der
      Implementer misst am Stand seiner Arbeit beide Digests nach: jedes Ziel
      aus `d-check.mk` am Bestand (Exit, stdout, stderr) und eine Kopie im
      Scratchpad mit mindestens einem Verstoß je Grund-Code der Tabelle in
      [`SPEC-040`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge),
      dazu `core-drift-vcs`, `commit-untraceable`, den Leerfall von
      `make doc-immutable`
      ([`SPEC-039`](../../../../spec/pflichtenheft.md#7-festlegungen-der-harness-werkzeuge))
      und die Exit-2-Fälle. Die Versionstabelle in §3 trägt danach je Zeile ein
      Urteil mit Beleg; eine Erweiterung hat vor dem Pin-Commit ihre ADR oder
      ihr Verdikt.
- [ ] **Hebung ohne geänderte Aussage (Liefer-Punkt 2).** Erst `.d-check.yml`
      mit `trace.slices.file-pattern` (eigener Commit), dann `d-check.mk` mit
      Tag, Digest und den fünf fehlenden `--disable` an sieben Zielen.
      `make doc-trace` ist vor und nach beiden Commits byte-gleich;
      `make docs-check`, `make commit-traceability` und `make pin-stale-dcheck`
      enden mit Exit 0.
- [x] **ADR-Trigger beantwortet (Liefer-Punkt 3).** Die drei Fragen aus §3
      haben ein Verdikt des Architect unter `docs/reviews/`:
      `architect-verdict-dcheck-v0-94-0-adr-trigger`.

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
| `.d-check.yml` (`trace.slices.file-pattern`) | update, erster Commit | hält die heutige Slice-Erkennung der RTM fest |
| `d-check.mk` (`DCHECK_IMAGE`, `DCHECK_DIGEST`, sieben Modul-Listen) | update, zweiter Commit | Pin; `--disable` für `mentions`, `file`, `metrics`, `pinsync`, `linelength`. Im selben Commit, weil v0.86.1 bei `--disable metrics` mit Exit 2 endet |
| `harness/targets/doc-trace.md` | update | ein Satz: die RTM zählt nur Slices mit Ziffern-Kennung, warum und wo das steht |
| `spec/pflichtenheft.md`, `harness/sensors/docs-check.md` | keine | kein Satz bewegt sich, solange Liefer-Punkt 1 keinen Unterschied zeigt |
| Testdateien | keine | der Beleg ist der Vergleich aus Liefer-Punkt 1 |

**Werte** (gemessen mit `docker buildx imagetools inspect`, gleich dem Digest
der Release-Notiz):

```text
ghcr.io/pt9912/d-check  v0.86.1 -> v0.94.0  sha256:93734a1b3deb9c2c30195b84ba53e78a110e6b66de32cbdcc9b4f7968b49faf0
```

**Schlüssel** (gemessen: mit v0.86.1 und mit v0.94.0 ist die RTM damit
byte-gleich der heutigen, als Tabelle; mit v0.94.0 auch als `--json`):

```yaml
trace:
  slices:
    file-pattern: '^(slice-\d+)-.*\.md$'
```

**Versionen** (Changelog am Tag `v0.94.0` und Quelltext-Diff
`v0.86.1..v0.94.0` der bestehenden Module vom Planner gelesen; Vorschlag des
Planners, das Urteil fällt in Liefer-Punkt 1):

| Version | Änderung | Vorschlag |
|---|---|---|
| 0.87.0 | `trace.requirements` auch als Liste | keine Änderung, Objekt-Form bleibt |
| 0.87.1 | Abhängigkeiten, darunter die git-Bibliothek | keine Änderung |
| 0.88.0 | **`--trace` erkennt ohne `file-pattern` auch Slices mit Namens-Kennung**; `hostpaths.variables` (opt-in) | **RTM ändert sich**, durch den Schlüssel oben aufgehoben; `hostpaths` unverändert |
| 0.89.0 | Ziel `doc-manual` in `--print-mk` | keine Änderung |
| 0.90.0 | Modul `metrics` (opt-in) | keine Änderung |
| 0.91.0 | Modul `pinsync` (opt-in) | keine Änderung |
| 0.92.0 | Modul `linelength` (opt-in, Zeichen je Markdown-Zeile); Abhängigkeiten (eine CVE) | keine Änderung |
| 0.93.0 | `vcs.follow-renames` (opt-in); `vcs --staged` meldet einen Gitlink an der Stelle einer immutablen Datei als `core-drift-vcs` statt Exit 2 | keine Änderung am Bestand; nur `STAGED=1`, beides ist rot |
| 0.94.0 | `--version`; Vorschlagsname `spec/specification.md` in `--print-config` | keine Änderung, kein Ziel ruft es |

**Messungen des Planners** (`e31ab671`, alt gegen neu):

- **Bestand:** je Ziel gleicher Exit, stdout und stderr, außer `doc-usage` und
  der RTM. Gemessen auch `make doc-immutable` mit einer Range ohne und einer mit
  geänderten MR-Dateien, im Leerfall (Exit 2) und mit `STAGED=1`.
- **Mutierte Kopie:** 20 Befunde in neun Grund-Codes (`target-missing`,
  `anchor-missing`, `id-unlinked`, `matrix-forbidden`, `version-stale`,
  `hostpath-forbidden`, `section-cell-undersized`, `section-pattern-missing`,
  `target-untracked`), dazu `core-drift-vcs` und `commit-untraceable`: gleiche
  Befundzeilen, gleicher Exit. Die übrigen Codes der Festlegung fehlen noch.
- **RTM:** Beide Stände drucken `84 Anforderung(en), 0 Waise(n).`; die Spalte
  *Slices* ändert sich in 53 Zeilen, die Zahl genannter Slices steigt von 6 auf
  122. Die Prüfung wird schwächer: Eine Probe-Anforderung, die nur ein Plan in
  `open/` nennt, ist mit v0.86.1 `WAISE` (`doc-complete` Exit 1) und mit v0.94.0
  `ok` (Exit 0). Ohne `trace.coverage` sind es 63 gegen 25 Waisen.
- **Modul-Listen:** Mit einem probeweise aktivierten Modul `file` meldet das
  isolierte `doc-tracked` dessen Befund mit, solange `--disable file` fehlt.

**Fragen an den Architect** (Liefer-Punkt 3; keine hält den Pin-Commit auf, weil
kein Ziel etwas anderes meldet):

1. [`ADR-0072`](../../adr/0072-hostpaths-modul-aktiviert-ohne-ausnahme.md)
   Trigger (a) nennt ein entstehendes „Ventil/Marker“ in `hostpaths`. v0.88.0
   bringt `variables` und lässt `exempt-targets` auf Variablen zu, beides
   ungesetzt. Tritt der Trigger ein, und soll die Regel `$HOME/…` decken?
2. [`ADR-0157`](../../adr/0157-zitat-korrektur-reichweite-nach-aussage-und-mr-pins.md)
   Trigger (b) und
   [`ADR-0160`](../../adr/0160-teil-range-leer-test-und-hostpaths-home-relativ.md)
   Trigger (a) nennen eine Normalisierung im Core durch `vcs`.
   `vcs.follow-renames` gleicht Linkziele auf umbenannte Dateien an, sonst
   nichts. Tritt einer der beiden ein?
3. [`ADR-0162`](../../adr/0162-schaerft-spec-038-039-und-umzug-aufgeloester-mr-eintraege.md)
   Trigger (a) verlangt eine Erlaubnis für den Umzug nach `done/`. Gemessen:
   der Umzug eines MR-Eintrags bleibt auch mit `follow-renames: true`
   `core-drift-vcs`. Vorschlag: nicht eingetreten.

Beantwortet im Architect-Verdikt `architect-verdict-dcheck-v0-94-0-adr-trigger`:
keiner der Trigger ist eingetreten, beide Schlüssel bleiben ungesetzt.

Ohne Treffer in `--print-config` und Changelog: `ADR-0163` Trigger (a) (kein
neuer Schlüssel unter `matrix`), `ADR-0045` Trigger (a) (kein neuer Schlüssel
unter `commits`).

- **Zeigt Liefer-Punkt 1 eine Erweiterung oder Abschwächung eines Gates:** der
  Pin bleibt auf v0.86.1, bis das Verdikt vorliegt; weder `.d-check.yml` noch ein
  Doku-Text wird angepasst, um grün zu werden.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `e31ab671`:

```suchlauf
e31ab671 1 -n -E '3e0b9779' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 1 -n -E '0\.86\.1' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 7 -n -e '--disable reviews' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 0 -n -E 'file-pattern|trace\.slices' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 29 -n -E -e 'doc-trace|--trace' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
e31ab671 4 -n -E 'acht(en)? Module' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  Digest, Version und Modul-Listen stehen nur in `d-check.mk`. „Acht Module“
  bleibt wahr, die Liste `modules:` ändert sich nicht. Der Implementer ergänzt
  die `diff`-Zeilen.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen Slice (WIP-Limit
1). Vorgesehen ist er nach `slice-driving-adapter-outbound-trennung` und vor
`slice-pin-hebung-d-migrate-v1-18-1`; fachlich hängt er von keinem der beiden ab.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): ein Satz
  der Festlegung zu `make docs-check` gilt mit v0.94.0 nicht mehr und verlangt
  einen Spec-Nachzug.
- `in-progress` → `open` (blockiert — Carveout?): eine Reichweiten-Änderung
  wartet auf das Verdikt des Architect. Kein Carveout, der alte Pin bleibt grün.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, der Post-Push-Lauf `ci` am gepushten Stand der Hebung ist gelesen und
grün, und §7 trägt einen Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Eine nicht im Changelog genannte Änderung verschiebt die Reichweite.** Der
  Vergleich deckt die Grund-Codes mit je einer Form, nicht jede Randform. —
  **Ausgang:** offen bis Closure.
- **Die RTM bleibt für Slices mit Namens-Kennung blind.** Der Schlüssel hält den
  heutigen Stand; seit `slice-105` tragen neue Slices Namen, die Spalte *Slices*
  altert also. Adresse: `slice-doc-trace-namens-slices-aus-done`. — **Ausgang:**
  offen bis Closure.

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
nach d-check, Pin, Gate und Modul durchgesehen; Zähler ist die Zahl der Dateien
unter `evidence/`:

- [`BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger`](../observations/BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger/observation.md)
  — 3×, verkörpert in
  [`harness/targets/pin-stale.md`](../../../../harness/targets/pin-stale.md);
  Liefer-Punkt 1 folgt der Regel.
- [`BEO-PGC/bump-messliste-unvollstaendig-gegen-zielliste`](../observations/BEO-PGC/bump-messliste-unvollstaendig-gegen-zielliste/observation.md)
  — 1×, offen; die Messliste ist aus `d-check.mk` abgeleitet. Sie hat hier
  getragen: der einzige Unterschied liegt in `doc-trace` und `doc-complete`.
- [`BEO-PGC/modul-reviews-inaktiv-aktivierung-trifft-bestand`](../observations/BEO-PGC/modul-reviews-inaktiv-aktivierung-trifft-bestand/observation.md)
  — 1×, offen; `--enable reviews` meldet am Bestand mit beiden Ständen 135
  Befunde, v0.94.0 ändert daran nichts.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
