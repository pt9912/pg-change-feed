# Architect-Verdikt — d-check v0.94.0: Trigger von ADR-0072, ADR-0157, ADR-0160 und ADR-0162

**Datum:** 2026-12-24 · **Stand:** `03a173d4` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:**
`slice-gate-werkzeug-dcheck-v0-94-0` §3 „Fragen an den Architect“, Liefer-Punkt 3.

**Bezug:** [`ADR-0072`](../plan/adr/0072-hostpaths-modul-aktiviert-ohne-ausnahme.md) ·
[`ADR-0157`](../plan/adr/0157-zitat-korrektur-reichweite-nach-aussage-und-mr-pins.md) ·
[`ADR-0160`](../plan/adr/0160-teil-range-leer-test-und-hostpaths-home-relativ.md) ·
[`ADR-0161`](../plan/adr/0161-baseline-pins-in-adrs-und-mr-eintraegen-eingefroren.md) ·
[`ADR-0162`](../plan/adr/0162-schaerft-spec-038-039-und-umzug-aufgeloester-mr-eintraege.md).

**Ergebnis: Keiner der Trigger verlangt eine Folge-ADR. `.d-check.yml` bekommt
weder `hostpaths.variables` noch `vcs.follow-renames`.** Liefer-Punkt 3 ist damit
beantwortet; der Pin-Commit wartet auf keine dieser Fragen.

Alle Messungen: d-check v0.94.0 (`93734a1b…`) an Klonen von `03a173d4`; Changelog,
Quelltext und `--print-config` am Tag `v0.94.0` gelesen. Die `vcs`-Läufe schalten
wie `make doc-immutable` alle anderen Module ab.

## 1. `hostpaths.variables` und ADR-0072 Trigger (a)

**Verdikt: nicht eingetreten; die Regel deckt `$HOME/…` weiterhin nicht.** Der
Trigger nennt Präfixliste, Windows-Muster, Fence-Behandlung und ein entstehendes
Ventil. v0.88.0 bringt eine zusätzliche Erkennung, die ohne Schlüssel aus ist. Das
Ventil `exempt-targets` ist älter, `ADR-0160` Entscheidung 4 hat es behandelt; neu
sind nur Globs, die mit einer gelisteten Variablen beginnen.

Die Nachmessung, die der Trigger verlangte, ergibt dasselbe:

| Lauf | Exit | Befunde |
|---|---|---|
| Bestand, `variables: [HOME]` | 1 | 1: `slice-gate-werkzeug-dcheck-v0-94-0`, die Frage selbst (Zeile 189) |
| dazu eine Probe-Datei mit `$HOME`- und `${HOME}`-Pfad | 1 | 3 |
| dieselbe Probe-Datei ohne den Schlüssel | 0 | 0 |

Kein Dokument, das der Lauf liest, nennt einen echten Pfad dieser Form in Prosa
oder Inline-Code. Eine Regel dagegen hätte heute keinen Fall. Akzeptiertes Negativ:
Ein künftiger `$HOME`-Pfad in einem Dokument bleibt vom Gate ungemeldet. Der
Schlüssel steht bereit, wenn einer auftritt.

## 2. `vcs.follow-renames` und ADR-0157 Trigger (b), ADR-0160 Trigger (a)

**Verdikt: beide nicht eingetreten.** Beide meinen eine Normalisierung, die eine
Pin-Umstellung im Core unsichtbar macht. `follow-renames` setzt nur **Link-Ziele**
gleich, und nur, wenn die Zieldatei in der Range umbenannt wurde. Eine
Teilzeichenkette normalisiert es nicht.

| Range | ohne Schlüssel | mit `follow-renames: true` |
|---|---|---|
| Pin-Commit `484d20ec` | Exit 1, 4 Befunde | Exit 1, 4 Befunde |
| Pin-Commit `5d8855d9` | Exit 1, 4 Befunde | Exit 1, 4 Befunde |
| Form-Commit `3f88e0c2` (Link wird Inline-Code) | Exit 1, 4 Befunde | Exit 1, 4 Befunde |
| leere Range | Exit 2 | Exit 2 |
| Kunst-Repo: Ziel umbenannt und Link nachgezogen, ein Commit | Exit 1, 1 Befund | Exit 0 |
| Kunst-Repo: derselbe Pfad als Inline-Code nachgezogen | Exit 1, 1 Befund | Exit 1, 1 Befund |

Die fünfte Zeile zeigt die eine Überschneidung: Läge ein Bump samt Umbenennung der
Baseline-Dateien in einer Range, folgte der Schlüssel den Links. Diesen Fall gibt
es hier nicht mehr, weil `ADR-0161` die Pins einfriert. Übrig ist der Form-Commit,
und den lässt der Schlüssel rot. Teil-Ranges und Leer-Test bleiben nötig.

## 3. `vcs.follow-renames` und ADR-0162 Trigger (a)

**Verdikt: nicht eingetreten, der Vorschlag des Planners stimmt.**

| Range | ohne Schlüssel | mit `follow-renames: true` |
|---|---|---|
| Umzugs-Commit `8e00e831` allein | Exit 1, `core-drift-vcs` an `MR-001` | gleich |
| `fcff30ec..54b0d398` (Umzug in der Spanne) | Exit 1, `core-drift-vcs` an `MR-001` | gleich |

Das Changelog schließt „die Umbenennung der immutablen Datei selbst“ ausdrücklich
aus, und `--print-config` führt unter `vcs:` keinen Schlüssel, der einen Umzug nach
`done/` erlaubt. Die Teilung der Range um den Umzugs-Commit bleibt.

## 4. Vorgaben

**An** `slice-gate-werkzeug-dcheck-v0-94-0`, kein eigener Slice:

1. Liefer-Punkt 3 mit Verweis auf dieses Verdikt abhaken. §3 „Fragen an den
   Architect“ bekommt den Satz: „Beantwortet im Architect-Verdikt
   `architect-verdict-dcheck-v0-94-0-adr-trigger`: keiner der Trigger ist
   eingetreten, beide Schlüssel bleiben ungesetzt.“
2. `.d-check.yml` bekommt aus diesen Fragen keine Änderung. Der Commit zu
   `trace.slices.file-pattern` ist davon unberührt.
