# Slice gate-werkzeug-acheck-v0-26-0: a-check von v0.23.2 auf v0.26.0 heben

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

**Bezug:** [`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md)
und [`ADR-0068`](../../adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md)
(Reichweite von `make a-check`),
[`ADR-0051`](../../adr/0051-cicd-pipeline-github-actions.md) Entscheidung 7,
[`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Index-Digest als Pin-Form).

**Berührte Spec-Stellen:** — (die Schichten-Constraints bleiben unverändert).

**Verantwortlich:** pt9912 (Implementer-Agent im Auftrag).

**Autor:** Planner-Agent, direkt beauftragt. **Datum:** 2026-12-24.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ausgangslage (vom Planner am 2026-12-24 gemessen, Baum `a081ed6f`):** Label
`org.opencontainers.image.version` 0.23.2 am Pin, 0.26.0 an `:latest`. Beide
Stände gegen den Baum: Exit 0, `gesamt: 0 Befund(e)`, Ausgabe gleich; `--print-mk`
beider Stände gleich. Null Befunde belegen keine gleiche Reichweite
([`harness/targets/pin-stale.md`](../../../../harness/targets/pin-stale.md)
§Bump eines Gate-Werkzeugs).

**Ziel:** `make a-check` läuft mit v0.26.0, und je übersprungener Version ist
belegt, dass sich nicht ändert, was das Gate meldet oder durchlässt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Neue Schlüssel in `.a-check.yml`** (`coverage: fail`, `cycles: fail`,
  `allowed_imports`, `target_by_file` und weitere) — jeder erweitert die
  Architekturregel und braucht eine ADR
  ([`ADR-0068`](../../adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md)).
- **Die Festlegung von `make a-check` im Pflichtenheft** —
  `slice-spec-festlegungen-code-gates`; er misst am Digest, den `a-check.mk` bei
  seinem Start trägt.
- **Jede Veröffentlichung** (Server `v*`, SDKs `sdk-*-v*`) — sie braucht eine
  eigene Nutzerfreigabe; Versionsdateien bleiben unberührt.
- **Alte Werte in `Accepted` ADRs, `docs/reviews/`, `done/` und
  `observations/`** — Bestand, er nennt den Stand seiner Messung
  ([`AGENTS.md`](../../../../AGENTS.md) §3.5).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Reichweite je Version (Liefer-Punkt 1), vor dem Pin-Commit.** Die Tabelle
      in §3 trägt für 0.23.3, 0.23.4, 0.24.0, 0.25.0 und 0.26.0 „keine
      Reichweiten-Änderung“ mit Beleg oder die Änderung mit ihrem Artefakt (ADR
      oder Verdikt des Architect). Beleg ist neben dem Changelog ein Vergleich
      beider Stände an einer Kopie des Baums im Scratchpad mit je einem
      verbotenen Import für `wrong-direction` und `lateral-adapter` und einer
      Datei ohne Schicht: gleiche Befundzeilen, gleicher Exit.
- [x] **Hebung (Liefer-Punkt 2).** `a-check.mk` trägt den neuen Index-Digest;
      `make a-check`, `make a-check-graph` (Ausgabe alt gegen neu verglichen) und
      `make pin-stale-acheck` enden mit Exit 0.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [x] `make gates` grün (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — von der Slice-Closure selbst, nach dem `git mv`: die Roadmap führt unter *Offene Wellen* keine Welle.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `a-check.mk` (`A_CHECK_IMAGE`) | update | neuer Index-Digest, die eine Fundstelle |
| `harness/sensors/a-check.md` | update, nur falls gemessen | nur wenn sich Ausgabe oder Ausgänge ändern |
| Testdateien | keine | der Beleg ist der Vergleich aus Liefer-Punkt 1 |

**Wert** (übernommen aus dem Lauf des Auftraggebers, gleich dem Digest der
Release-Notiz v0.26.0; der Implementer misst neu):

```text
ghcr.io/pt9912/a-check  0.23.2 -> 0.26.0  sha256:dee4e097e106c1c2d2ab909ee8cec41e285b86a9a9ac19354d03b90b2cfa81db
```

**Versionen** (Changelog am Tag `v0.26.0` vom Planner gelesen; das Urteil je
Zeile fällt im Liefer-Punkt 1). `.a-check.yml` setzt auf oberster Ebene nur
`version`, `languages`, `layers`, `edges`, `composition_root` und `markers`,
die Schichten stehen als reine Glob-Listen; keiner der unten genannten Schlüssel
ist gesetzt (Datei vom Implementer ganz gelesen). Das Urteil stützt sich je Zeile
auf den Changelog-Abschnitt und auf `git diff <Vorgänger-Tag> <Tag>` im
a-check-Repo über den Go-Quelltext ohne Tests, `go.mod`, `go.sum` und das
`Dockerfile`; die Tags `v0.23.2` bis `v0.26.0` tragen lokal und auf dem Remote
denselben Commit (`git ls-remote --tags`):

| Version | Änderung laut Changelog | Urteil |
|---|---|---|
| 0.23.3 | Go-Toolchain | keine Reichweiten-Änderung — der Diff ändert allein das `Dockerfile` (Go 1.27.2 → 1.27.3), keinen Quelltext |
| 0.23.4 | Wortlaut des Port-Scope-Hinweises | keine Reichweiten-Änderung — `writePortScopeNotice` und `InertPortScopes` bekommen die Ursache; der Hinweis steht nur auf stderr und erscheint am Baum in keinem der beiden Stände |
| 0.24.0 | Schlüssel `acknowledge` (opt-in), Basis-Images | keine Reichweiten-Änderung — `acknowledge` wird nur an einer Schicht in Objektform gelesen und wirkt nur auf den Hinweis; keine Regel liest es |
| 0.25.0 | mehrere neue Regeln, alle opt-in; `forbidden_constructs` gilt an jeder Schicht | keine Reichweiten-Änderung — `CycleFindings`, `CoverageFindings`, `RootFindings`, `ImplementsFindings`, `BuildImports` und `layerListFindings` liefern ohne ihren Schlüssel nichts; `ruleFor` ändert nur den Weg der Build-Kanten; die Go-Extraktion ist unverändert. `--print-graph` meldet auf stderr zusätzlich Zyklen der konfigurierten Kanten; die Kanten dieses Repos bilden keinen |
| 0.26.0 | `target_by_file` (opt-in); Wortlaut von `construct-leak` bei Regex-`constructs`. Der Changelog führt beides am Tag unter *Unreleased*, einen Abschnitt 0.26.0 gibt es nicht | keine Reichweiten-Änderung — `layerOfTarget` fällt ohne `target_by_file` auf `layerOfCand` zurück; der Text-Zusatz entsteht nur aus einem `constructs`-Eintrag |

**Vergleich beider Stände** (v0.23.2 `2368f7b3…` gegen v0.26.0 `dee4e097…`,
gemessen 2026-12-24 auf Kopien von `git archive 8e6d5af6` im Scratchpad, je Fall
eine eingebaute Datei oder eine geänderte `.a-check.yml`; Aufruf wie in
`a-check.mk`; stdout und stderr je Fall mit `cmp` verglichen). In jeder Zeile
sind stdout, stderr und Exit beider Stände gleich:

| Fall | Exit alt/neu | Befunde alt/neu | Regel oder Hinweis |
|---|---|---|---|
| unveränderter Baum | 0/0 | 0/0 | — |
| `domain` → `ports` | 1/1 | 1/1 | `wrong-direction` |
| `adapters/driving/http` → `adapters/driven/natsnotify` | 1/1 | 1/1 | `lateral-adapter` |
| Datei ohne Schicht, ohne Import | 0/0 | 0/0 | Abdeckungs-Hinweis auf stderr |
| Datei ohne Schicht → `domain` | 1/1 | 1/1 | `wrong-direction` und Abdeckungs-Hinweis |
| Use Case → Adapter | 1/1 | 1/1 | `app-impurity` |
| Port → Adapter | 1/1 | 1/1 | `port-impurity` |
| `tooling` → `app` · `examples` → `domain` · `contract` → `domain` · `adapters` → `app` (vier Läufe) | je 1/1 | je 1/1 | `wrong-direction` |
| `cmd` → Adapter | 0/0 | 0/0 | Ausnahme `composition_root` |
| Importformen (Alias, Punkt, Rohstring, Block, Kommentar) in `domain` | 1/1 | 4/4 | `wrong-direction` |
| `edges` auf `ports` → `domain` verkürzt | 1/1 | 416/416 | alle Importe des Baums über Schichtgrenzen |
| dasselbe ohne `composition_root` | 1/1 | 639/639 | wie oben, dazu die Verdrahtung |
| `ignore_symbols` mit einem Treffer | 0/0 | 0/0 | Import `domain` → `ports` ausgenommen |
| unbekannter Schlüssel | 2/2 | 0/0 | Konfigurationsfehler |
| `adapters/driving/http` → `adapters/driving/grpc` | 0/0 | 0/0 | von beiden Ständen nicht gemeldet |
| Use Case → anderer Use Case | 0/0 | 0/0 | von beiden Ständen nicht gemeldet |

`--print-graph` und `--print-mk` geben in beiden Ständen dieselben Bytes aus;
`--print-config` (das Gerüst) nennt in v0.26.0 zusätzlich die neuen Schlüssel.

- **Bricht das Gate oder zeigt der Vergleich eine Erweiterung:** der Pin bleibt
  auf 0.23.2; `.a-check.yml` wird nicht angepasst, um grün zu werden. Eine
  Erweiterung geht an den Architect, ein echter Architekturverstoß im Baum wird
  ein eigener Slice.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `a081ed6f`:

```suchlauf
a081ed6f 1 -n -E '2368f7b3a84f' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 2 -n -E 'v0\.23\.2' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E '2368f7b3a84f' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
diff 1 -n -E 'dee4e097e106' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
a081ed6f 2 -n -E '2368f7b3' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
diff 1 -n -E '2368f7b3' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
a081ed6f 2 -n -E 'v?0\.23(\.[0-9]+)?([^0-9]|$)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
diff 2 -n -E 'v?0\.23(\.[0-9]+)?([^0-9]|$)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
a081ed6f 1 -n -E '(zehn|neun|10|9) Regel(modul|n)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
diff 1 -n -E '(zehn|neun|10|9) Regel(modul|n)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
a081ed6f 2 -n -E 'pfad(getrieben ausdr|ausdr)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
diff 2 -n -E 'pfad(getrieben ausdr|ausdr)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!.harness/baseline'
```

  Die Versionsnennungen und der gekürzte Digest stehen in
  `slice-spec-festlegungen-code-gates` §6 und beschreiben einen vergangenen Bump;
  sie bleiben. Eine Stand-Angabe ohne Versionsnummer trägt nur `ADR-0041`
  („zehn Regelmodule“): `Accepted`, sie nennt den Stand ihrer Abfassung. Die
  Aussage zur Ausdrückbarkeit der `time`-Regel (`ADR-0041` und
  `harness/sensors/a-check.md` §Grenze Punkt 3) ist in §7 gemeldet.
  `harness/sensors/a-check.md` bleibt unverändert: Ausgabe und Ausgänge sind
  in beiden Ständen gleich.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen Slice (WIP-Limit
1). Von den beiden anderen Hebe-Slices hängt er nicht ab.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Hebung verlangt
  Änderungen an Go-Quelltext oder `.a-check.yml`.
- `in-progress` → `open` (blockiert — Carveout?): eine Reichweiten-Erweiterung
  wartet auf das Verdikt des Architect. Kein Carveout, der alte Pin bleibt grün.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, die Post-Push-Läufe `ci`, `e2e` (PostgreSQL 17 und 18) und `examples`
am gepushten Stand der Hebung sind gelesen und grün, und §7 trägt einen
Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Eine nicht im Changelog genannte Änderung verschiebt die Reichweite.** Der
  Vergleich deckt nicht alle Befundklassen. — **Ausgang:** *entfallen* — das
  Review hat den Quelltext-Diff aller fünf Versionen gelesen und keine solche
  Änderung gefunden. Implementer, Review und Verifikation haben beide Stände
  getrennt an eigenen Kopien verglichen, auch an `app-impurity`,
  `port-impurity` und am Konfigurationsfehler: Befunde und Exit sind an der
  geltenden Konfiguration überall gleich.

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

**Belege des Implementers** (2026-12-24; Exit-Code je Lauf direkt gelesen):

| Lauf | Stand | Exit | Gedruckte Zeile oder Ergebnis |
|---|---|---|---|
| `docker buildx imagetools inspect` für `:latest` und für `:v0.26.0` | Registry | 0, 0 | beide `Digest: sha256:dee4e097e106c1c2d2ab909ee8cec41e285b86a9a9ac19354d03b90b2cfa81db`, Index mit `linux/amd64` und `linux/arm64`; Label `org.opencontainers.image.version` am Digest `0.26.0` |
| Vergleich beider Stände | Kopien von `8e6d5af6` | §3 | Tabelle in §3 |
| `make a-check` | `96374bc9` | 0 | `gesamt: 0 Befund(e)` |
| `make a-check-graph` mit altem und neuem Digest | Baum von `8e6d5af6` | 0, 0 | Mermaid-Ausgabe ohne die Kommandozeile von `make`: `cmp` Exit 0 |
| `make pin-stale-acheck` | `96374bc9` | 0 | `OK          A_CHECK_IMAGE (ghcr.io/pt9912/a-check:latest) == sha256:dee4e097…` |
| `make gates` | `96374bc9` | 0 | `gesamt: 0 Befund(e)`, `d-check: 1878 Datei(en) geprüft, 0 Befund(e)` |

**Gemeldet, nicht geändert** (Adressat Planner und Architect):

- **`time`-Regel.** v0.26.0 meldet einen `time`-Import in `domain` und `app`,
  wenn `.a-check.yml` `forbidden_constructs` mit dem Muster `"time"` an beiden
  Schichten trägt (Kopie: Exit 1, vier Befunde `forbidden-construct`, einer davon aus der
  eingebauten Datei); v0.23.2
  lehnt denselben Eintrag mit Exit 2 ab. Das berührt den
  Re-Evaluierungs-Trigger von
  [`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md) und
  `harness/sensors/a-check.md` §Grenze Punkt 3. Dieselbe Probe trifft im Bestand
  `internal/application/usecase/exportmetrics/service.go` und zwei Testdateien
  unter `internal/application/usecase/`; ob das der Regel aus
  [`ADR-0040`](../../adr/0040-clockport.md) widerspricht, ist nicht beurteilt.
  Den Import melden beide Stände schon über `tech` mit `^time$`; neu ist, dass
  `forbidden_constructs` den Aufruf je Schicht verbieten kann.
- **Regelnamen im Vertrag.** `harness/sensors/a-check.md` §Vertrag nennt
  `core-impurity`, `tech-leak` und `construct-leak`. In beiden Ständen kann
  keine davon an der geltenden `.a-check.yml` feuern: die Rolle `domain` folgt
  nur aus dem Schichtnamen `core` oder einem `role`-Schlüssel, `tech` und
  `constructs` sind nicht gesetzt. Ein verbotener Import aus `domain` wird als
  `wrong-direction` gemeldet.

**Beantwortet** sind beide Punkte im Architect-Verdikt
`architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen` und in
[`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md): Der
Trigger von
[`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md) ist
gegenstandslos, das Wanduhr-Verbot prüft künftig a-check, und der Vertrag wird
berichtigt. Die Umsetzung trägt `slice-acheck-wanduhr-verbot`; Pin,
`.a-check.yml` und Vertrag bleiben in diesem Slice unverändert.

**Post-Push-Läufe am Stand `3d01f458`** (gemessen mit `gh api`): `ci`
51534977302 grün; `e2e` 51534977214 grün (PostgreSQL 17 und 18), beide im
ersten Versuch; `examples` 51534977066 im ersten Versuch rot im Kotlin-Job
159269986127, im zweiten grün (C# und Kotlin). Der rote Versuch brach beim
Image-Bau in `./gradlew --no-daemon help` ab, weil `repo.maven.apache.org` mit
HTTP 429 antwortete; ein Test lief nicht. Den Neustart hat der Nutzer
freigegeben (übernommen vom Auftraggeber).

- **Was hat funktioniert:** Das Urteil je Version stand vor dem Pin-Commit.
  Review und Verifikation haben es mit eigenen Proben wiederholt und keinen
  Unterschied gefunden.
- **Was ging anders als geplant:** Der Vergleich beider Stände zeigte Mängel am
  Bestand, die nichts mit der Hebung zu tun haben: Der Vertrag nennt drei Regeln,
  die hier nicht feuern können, und verschweigt mehrere Formen, die a-check nicht
  meldet.
- **Befunde aus Review und Verifikation:**
  - F-1 (LOW, `time`-Regel unvollständig berichtet): oben am Punkt
    „`time`-Regel“ ergänzt.
  - F-2 (INFO, Rohstring-Import und Import hinter `;`), F-3 (INFO, Importe
    zwischen Driving Adaptern) und V-1 (INFO, dasselbe zwischen Driven
    Adaptern): keine Folge der Hebung. Die Grenzen nennt künftig
    `harness/sensors/a-check.md` §Grenze Punkt 3, Adresse ist
    `slice-acheck-wanduhr-verbot` (Liefer-Punkt 2).
- **Steering-Loop-Eintrag:** benannte Lücke, nicht verkörpert: Ein
  Sensor-Vertrag kann Regeln zusagen, die an der geltenden Konfiguration nicht
  feuern. Ein Vergleich zweier Werkzeugstände zeigt das nicht, beide sind gleich
  still; erst eine Probe je im Vertrag genannter Regel zeigt es.
- **Trigger-Audit:** ADR — der Trigger von
  [`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md) ist
  mit [`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)
  beantwortet. Carveout — keiner aktiv. Coverage-Gate — Endstufe 80. Hard Rule —
  nichts fällig.
- **Beobachtungs-Register (`../observations/`):**
  - `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open/`: Beleg
    `evidence/slice-gate-werkzeug-acheck-v0-26-0.md` ergänzt (F-2, F-3, V-1) —
    Zähler 3×, **Schwelle erreicht**. Den Ausgang entscheidet der Architect;
    die Vorlage steht in der `state.md`, die Frist ist die Closure von
    `slice-acheck-wanduhr-verbot` (dort §2).
  - `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot/`: neu angelegt mit zwei
    Belegen, `evidence/slice-gate-werkzeug-acheck-v0-26-0.md` und nachgetragen
    `evidence/slice-go-1-27-5-digest-und-protobuf-dev.md` (dort nur in der
    Closure-Notiz benannt) — Zähler 2×, offen.
  - Unter dem Deckel, ohne Datei: Review F-1 (LOW, vor dem Merge gefunden,
    Träger-Typ Slice-Plan) in
    `BEO-PGC/dod-begruendung-unzutreffende-tatsachenbehauptung` (13×).
- **Folge-Slices:** `slice-acheck-wanduhr-verbot`.
- **Risiken aus §6:** ein Risiko, *entfallen*; Beleg in §6.
- **Drei Paarungen** (nach dem `git mv` `f02e5083` gemessen): Anker — kein
  Eintrag trägt das Feld. Folge-Slice — `slice-acheck-wanduhr-verbot` liegt in
  `open/` und führt F-2, F-3 und V-1 in §3. Register — die drei genannten
  Verzeichnisse existieren mit 3, 2 und 13 Dateien unter `evidence/`. Kein
  Verweis auf den alten Pfad außerhalb von `docs/reviews/`. Ergebnis: getragen.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Stand
`a081ed6f` durchgegangen; Zähler ist die Zahl der Dateien unter `evidence/`:

- [`BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger`](../observations/BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger/observation.md)
  — 3×, verkörpert in
  [`harness/targets/pin-stale.md`](../../../../harness/targets/pin-stale.md);
  Liefer-Punkt 1 folgt der Regel.
- [`BEO-PGC/bump-messliste-unvollstaendig-gegen-zielliste`](../observations/BEO-PGC/bump-messliste-unvollstaendig-gegen-zielliste/observation.md)
  — 1×, offen; die gemessenen Ziele sind aus `a-check.mk` abgeleitet (`a-check`,
  `a-check-graph`).

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
