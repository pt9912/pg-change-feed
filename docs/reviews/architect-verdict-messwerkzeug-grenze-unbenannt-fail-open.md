# Architect-Verdikt — Ausgang für `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open` (3×)

**Datum:** 2026-12-24 · **Stand:** `6acbb357` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:** Schwelle 3×
erreicht; Bedingung vor der Closure von `slice-acheck-wanduhr-verbot`.

**Bezug:** [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md) ·
[`AGENTS.md`](../../AGENTS.md) §3.12, §4.

**Verdikt: verkörpert**, als zweite Regel in `AGENTS.md` §4. Kein Punkt in
`.harness/skills/reviewer.md`, kein Sensor, keine ADR, kein Folge-Slice.

## 1. Reicht eine bestehende Regel?

Nicht ganz (gelesen am Stand oben):

- **Baseline** `grundlagen-harness-dateien.md`, `gate.template.md`: Der Vertrag
  trägt, „was sein Grün nicht abdeckt“. Das nennt den Ort. Die drei betroffenen
  Verträge haben einen Grenz-Abschnitt und nannten die Form trotzdem nicht.
- **`AGENTS.md` §3.12 Instanz B** verlangt einen Beleg-Anker für
  Tatsachenbehauptungen in Plan oder Begründung, nennt aber keine
  Werkzeug-Verträge.
- **`.harness/skills/reviewer.md`** führt keinen Punkt dazu und braucht keinen: In
  allen drei Vorgängen fand das Review eine solche Form. Zu schärfen ist die
  Seite, die den Vertrag schreibt.

## 2. Was die Regel an den drei Fällen ändert (hergeleitet, nicht erprobt)

| Fall | Wirkung |
|---|---|
| d-check (Review F-7) | verhindert: Die Lücken standen in der ADR, waren also bekannt, und fehlten im Vertrag |
| a-check, laterale Adapter (F-3, V-1) | verhindert, wenn der gefahrene Fall zwei Adapter derselben Seite nimmt; `driving` → `driven` allein genügt der Regel und lässt die Lücke stehen |
| a-check, Importformen (F-2); `zitat-vergleich` (vier Review-Läufe) | nicht verhindert, die Form war unbekannt; die Regel legt fest, was nach dem Fund geschieht |

Der Rest ist ein **akzeptiertes Negativ**: Die Menge konstruierter Formen ist
offen, eine Suchpflicht hätte kein Ende.

Dass auch eine **Grenze** gefahren wird, stützt ein vierter Fall: Der vorgegebene
Text für `harness/sensors/a-check.md` nannte `time` hinter `;` als ungemeldet; die
Probe des Implementers zeigte das Gegenteil, bevor der Text committet war. Er
bekommt keinen eigenen Beleg im Register, weil sein Slice nicht geschlossen ist
und die Richtung umgekehrt war (zu viel als Grenze genannt).

## 3. Verworfen

- **Eine Probe je genannter Regel auch im Bestand** (Vorlage in `state.md`):
  Aufwand über alle Verträge ohne Anlass. Ein bestehender Vertrag wird
  nachgezogen, wenn eine Form bekannt wird. Einen dauerhaften Testfall verlangt
  die Regel nicht; das ist `BEO-PGC/werkzeugvertrag-zusage-ohne-testfall` (1×,
  offen).
- **„Mehrdeutigkeit endet mit Exit 2“ für alle Werkzeuge:** Das ist eine
  Festlegung je Werkzeug und gehört ins Pflichtenheft; für `make zitat-vergleich`
  steht sie dort. An fremden Werkzeugen (zwei der drei Fälle) ist sie nicht
  durchsetzbar.
- **Sensor:** Er müsste die unbekannte Form kennen.
- **Gestrichen:** Die Ursache besteht fort.

## 4. Übergabe

Mit der Übernahme dieses Commits ist die Bedingung „Ausgang“ in §2 des Plans von
`slice-acheck-wanduhr-verbot` erfüllt; das Häkchen setzt der Planner.
