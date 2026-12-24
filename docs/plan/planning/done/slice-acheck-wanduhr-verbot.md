# Slice acheck-wanduhr-verbot: `make a-check` verbietet den Wanduhr-Aufruf in Domain, Ports und Use Cases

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

**Bezug:** [`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)
(Folgepflicht, die dieser Slice trägt),
[`ADR-0040`](../../adr/0040-clockport.md) (`ClockPort`),
[`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md)
(`make a-check` als Maschinenform). Keine `LH-*`-Anforderung ist berührt.

**Berührte Spec-Stellen:** [`ARC-004`](../../../../spec/architecture.md) — nur
gehalten.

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

**Ausgangslage:** Das Wanduhr-Verbot aus
[`ADR-0040`](../../adr/0040-clockport.md) prüft bisher nur das Review. Der Bestand
hält es ein (gemessen vom Architect an `03a173d4`, übernommen aus
[`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)). Der
Vertrag `harness/sensors/a-check.md` nennt außerdem drei Regeln, die an der
geltenden `.a-check.yml` nicht feuern können, und verschweigt Formen, die a-check
nicht meldet.

**Ziel:** Ein direkter Wanduhr-Aufruf in Ports oder Use Cases und ein
`time`-Import in der Domain machen `make a-check` rot, und der Vertrag sagt, was
das Gate meldet und was nicht.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Go-Code** — Schicht-Abgrenzung: der Bestand entspricht der Regel, kein Import
  und kein Aufruf ändert sich.
- **Weitere Regeln in `.a-check.yml`** (`role: domain`, `tech` für Treiber,
  getrennte Globs für Driving und Driven Adapter) — der Architect hat sie im
  Verdikt `architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen` §3 geprüft
  und nicht aufgenommen; jede wäre eine neue Architekturregel mit eigener ADR.
- **Driving Adapter, die `port/outbound` importieren** — ein anderer Vorgang mit
  eigener Entscheidung (Verdikt `architect-verdict-driving-adapter-outbound-ports`);
  sie braucht zuerst eine Folge-ADR.
- **Die Festlegung von `make a-check` im Pflichtenheft** —
  `slice-spec-festlegungen-code-gates`; er misst den Vertrag, den dieser Slice
  berichtigt.
- **Der Pin in `a-check.mk`** — Bestand: v0.26.0 kann den Schlüssel.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Regel (Liefer-Punkt 1).** `.a-check.yml` trägt den Block aus §3.
      `make a-check` am Bestand Exit 0 mit `gesamt: 0 Befund(e)`; auf einer Kopie im
      Scratchpad wird je ein Verstoß in Domain, Ports und Use Case rot gesehen.
      Beleg: §7, Tabelle „Gemeldet“.
- [x] **Vertrag und Index (Liefer-Punkt 2).** `harness/sensors/a-check.md`
      (§Vertrag, §Grenze Punkt 3, §Bindung) und die Zeile `make a-check` in
      `harness/README.md` §Sensors tragen die Texte aus §3. Beleg: Commit
      `6a948cb0`, §Grenze Punkt 3 in der Schlussfassung aus der Fixrunde; Läufe
      in §7.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [x] `make gates` Exit 0 (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9). Beleg: Lauf auf `6a948cb0` mit
      diesem Plan im Arbeitsbaum, Exit 0; der Lauf am Plan-Commit steht im Bericht.
- [x] **Bedingung vor der Closure — Ausgang für**
      `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open` (3×): Der Architect weist
      ihn zu; die Vorlage steht in der `state.md` des Eintrags. Kein Liefer-Punkt
      und keine Bedingung für den Start. Beleg: *verkörpert* in
      [`AGENTS.md`](../../../../AGENTS.md) §4, zweite Regel; Verdikt
      `architect-verdict-messwerkzeug-grenze-unbenannt-fail-open`.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
      Beleg: `review-slice-acheck-wanduhr-verbot` (Commit `1b632fe1`), 0 HIGH,
      0 MEDIUM, 1 LOW, 3 INFO; F-1 und F-2 beantwortet durch
      `architect-verdict-acheck-grenze-punkt-3-schluss`.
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
| `.a-check.yml` | update | Block `forbidden_constructs` ([`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) Entscheidung 2) |
| `harness/sensors/a-check.md` | update | §Vertrag, §Grenze Punkt 3, §Bindung |
| `harness/README.md` §Sensors | update | Zeile `make a-check`: Vertrag und Bindung |
| `AGENTS.md` §4, `state.md` zu `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open`, drei Verdikte unter `docs/reviews/` | übernommen | Artefakte des Architect (`20f515ae`, `d5e8ef93`, `c67bc535`): Text zu §Grenze Punkt 3 und Ausgang des Register-Eintrags |
| Testdateien | keine | der Beleg sind die drei Verstöße auf der Kopie |

**Texte des Architect** (wörtlich aus dem Verdikt
`architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen` §4; weicht etwas ab,
gilt das Verdikt).

1. `.a-check.yml`, vor dem Kommentar zu `composition_root`:

```yaml
# Wanduhr (`ADR-0165`): Ports und Use Cases lesen die Zeit über den
# `ClockPort`, die Domain importiert `time` nicht. Die Muster sind Text: ein
# Alias-Import (`import t "time"`) in Ports oder Use Cases bleibt ungemeldet.
forbidden_constructs:
  domain: ['"time"']
  ports: ["time.Now", "time.Since", "time.Until"]
  app: ["time.Now", "time.Since", "time.Until"]
```

2. `harness/sensors/a-check.md` §Vertrag, der Teil ab „Abhängigkeiten zeigen nach
   innen“, wird ersetzt durch:

```text
Abhängigkeiten zeigen nach innen (`wrong-direction`, `app-impurity`,
`port-impurity`), Driving und Driven Adapter importieren einander nicht
(`lateral-adapter`), und Domain, Ports und Use Cases lesen die Wanduhr nicht
direkt (`forbidden-construct`, in Ports `port-impurity`; `ADR-0165`).
Dateien unter `composition_root` sind von diesen Regeln ausgenommen.
```

   §Grenze Punkt 3 wird ersetzt durch (Quelle dieses Textes ist das Verdikt
   `architect-verdict-acheck-grenze-punkt-3-schluss` §1; es löst die Texte zu
   Punkt 3 aus den beiden früheren Verdikten ab):

```text
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Seite; ein Driven Adapter, der
   einen Inbound Port importiert; ein Import von `internal/bootstrap`; ein
   Import einer anderen Schicht in unüblicher Schreibweise, etwa als Rohstring
   oder hinter `;`. Das Wanduhr-Verbot sucht die Muster aus `.a-check.yml` als
   Text je Zeile, ohne Kommentare; Importe und Symbole kennt es nicht.
   Ungemeldet bleibt deshalb jede Schreibweise, in der das Muster nicht
   zusammenhängend dasteht, etwa ein Rohstring-Import von `time` in der Domain,
   ein Alias, ein Punkt-Import oder ein Umbruch nach `time.` in Ports und Use
   Cases. Diese Fälle bleiben Review-Prüfpflicht. Umgekehrt wird jeder Text
   gemeldet, der das Muster enthält, etwa ein Zeichenketten-Literal oder
   `uptime.Now`.
```

   `ADR-0165` steht im Vertragstext und in §Bindung als Link.

3. `harness/README.md` §Sensors, Zeile `make a-check`: Bindung zusätzlich
   `ADR-0165` als Link, Vertrag:

```text
prüft die Hexagon-Schichten-Edges und das Wanduhr-Verbot aus `.a-check.yml` gegen den Go-Baum — netzlos, read-only, digest-gepinntes Release-Image
```

- **Probe auf der Kopie:** `git archive` des Arbeitsstands in ein eigenes
  Verzeichnis im Scratchpad, je Schicht eine eingebaute Go-Datei; Aufruf wie in
  `a-check.mk`. §7 nennt je Fall Datei, Befundzeile und Exit.
- **Die Überschrift** von `harness/sensors/a-check.md` nennt nur die
  Schichten-Edges. Sie bleibt wahr und gehört nicht zur Vorgabe; sie ändert sich
  nicht.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `f02e5083`:

```suchlauf
f02e5083 5 -n -E 'core-impurity|tech-leak|construct-leak|lateral getrennt' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
f02e5083 6 -n -E 'forbidden[_-]construct' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
f02e5083 6 -n -E 'pfad(getrieben ausdr|ausdr)|`time`-(Import|Regel)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
f02e5083 2 -n -E 'Hexagon-Schichten-Edges (aus|gegen)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
f02e5083 3 -n -E 'Review-Prüfpflicht|Wanduhr-Verbot|Alias-Import' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline' ':!docs/plan/adr'
diff 1 -n -E 'core-impurity|tech-leak|construct-leak|lateral getrennt' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 8 -n -E 'forbidden[_-]construct' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 4 -n -E 'pfad(getrieben ausdr|ausdr)|`time`-(Import|Regel)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E 'Hexagon-Schichten-Edges (aus|gegen)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 6 -n -E 'Review-Prüfpflicht|Wanduhr-Verbot|Alias-Import' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline' ':!docs/plan/adr'
```

  Außerhalb von `Accepted` ADRs stehen am Parent alle Treffer der ersten vier
  Muster in `harness/sensors/a-check.md` und `harness/README.md`. Das fünfte
  Muster lässt `docs/plan/adr` aus, weil das Wort dort in vielen fremden
  Entscheidungen steht.

  **Gefunden** (Stand `diff`): In den ersten vier Mustern bleiben neben
  `Accepted` ADRs nur `.a-check.yml`, der Vertrag und dessen Überschrift, die laut
  Plan bleibt. Das fünfte trifft diese Träger, die Index-Zeile und zwei fremde
  Stellen: `harness/sensors/docs-check.md` (anderer Gegenstand) und
  `spec/architecture.md` §2. Dort steht „solange dieses Gate nicht existiert, ist
  sie Review-Prüfpflicht“ über die Abhängigkeitsregel; der Satz ist bedingt, und
  dieser Slice bewegt ihn nicht. **Nicht gefunden:** ein weiterer Träger, der das
  Wanduhr-Verbot als ungeprüft beschreibt.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-gate-werkzeug-acheck-v0-26-0` liegt in
`done/` (der Schlüssel an Ports und Use Cases braucht den gehobenen Pin), und
`in-progress/` trägt keinen Slice (WIP-Limit 1). Vorgesehen ist er vor
`slice-spec-festlegungen-code-gates`.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): der Block meldet am
  Bestand einen Befund, der Go-Code verlangt.
- `in-progress` → `open` (blockiert — Carveout?): eine Probe widerspricht einem
  Text des Architect. Der Text wird nicht selbst umformuliert, die Frage geht an
  den Architect ([`AGENTS.md`](../../../../AGENTS.md) §3.5). Kein Carveout, das
  Gate bleibt am alten Stand grün.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, der Post-Push-Lauf `ci` am gepushten Stand der Regel ist gelesen und
grün, und §7 trägt einen Lerneintrag. `e2e` und `examples` tragen nichts bei:
kein Code und kein Image ändert sich.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Ein Satz des Vertrags stimmt an einer Stelle nicht, die niemand geprobt hat.**
  Der Architect hat je Schicht ein Paket gemessen, die übrigen sind aus den Globs
  hergeleitet; §Grenze Punkt 3 nennt mehrere ungemeldete Formen. Zu belegen durch
  eine Probe je Form. — **Ausgang:** *entfallen*. Jede in §Vertrag und §Grenze
  Punkt 3 genannte Form ist gefahren (Belege in §7, wiederholt in Review und
  Verifikation), und die geltende Fassung ist an keiner widerlegt; nicht jede
  Form lief in jedem Paket. Eine Probe widerlegte den ersten Text des Architect
  („`time` hinter `;`“), bevor er committet war.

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

### Belege des Implementers

**Aufbau.** a-check v0.26.0 (`dee4e097…`, der Pin aus `a-check.mk`) auf einer
`git archive`-Kopie im Scratchpad. Deren `.a-check.yml` ist byte-gleich mit der
aus Commit `6a948cb0` (`cmp`, Exit 0). Je Fall liegt eine Datei `zz_probe.go` im
genannten Paket und wird danach entfernt. Aufruf:
`docker run --rm --network none -v <Kopie>:/src:ro <Image> /src`, Exit-Code
direkt gelesen. „Port“ ist `internal/application/port/outbound`, „Use Case“
`internal/application/usecase/capture`, „Domain“ `internal/domain/model`.

**Bestand.** `make a-check` am Commit `6a948cb0`: `gesamt: 0 Befund(e)`, Exit 0.

**Gemeldet** (je Exit 1):

| Eingebaut | Ort | Gedruckte Befundzeile (Pfad gekürzt auf `zz_probe.go`) |
|---|---|---|
| `import "time"`; `import t "time"` | Domain | je `zz_probe.go:3: forbidden-construct: verbotenes Konstrukt: "time"` |
| `time.Now()`, `time.Since(a)`, `time.Until(a)` | Port, auch `port/inbound` | `zz_probe.go:5: port-impurity: verbotenes Konstrukt: time.Now`, `:6` `time.Since`, `:7` `time.Until` |
| dieselben drei Aufrufe | Use Case | `zz_probe.go:5: forbidden-construct: verbotenes Konstrukt: time.Now`, `:6` `time.Since`, `:7` `time.Until` |
| Literal `"time"` ohne Import | Domain | `zz_probe.go:3: forbidden-construct: verbotenes Konstrukt: "time"` |
| Literale `"time.Now"`, `"time.Since"`, `"time.Until"` | Port | `zz_probe.go:3: port-impurity: verbotenes Konstrukt: time.Now`, `:4` `time.Since`, `:5` `time.Until` |
| dieselben Literale | Use Case | wie im Port, Regel `forbidden-construct` |
| `time` hinter `;`, im Block und einzeilig | Domain | `zz_probe.go:4:` bzw. `:3: forbidden-construct: verbotenes Konstrukt: "time"` |
| Import des Outbound Ports | Domain | `zz_probe.go:3: wrong-direction: domain -> ports (…/port/outbound)` |
| Import eines Adapters | Port | `zz_probe.go:3: port-impurity: Port importiert …/driven/systemclock` |
| Import eines Adapters | Use Case | `zz_probe.go:3: app-impurity: Application importiert …/driven/systemclock` |
| Import der anderen Adapter-Seite | `driving/http`, `driven/natsstream` | `zz_probe.go:3: lateral-adapter: Adapter importiert anderen Adapter …` |

**Nicht gemeldet** (je `gesamt: 0 Befund(e)`, Exit 0):

| Eingebaut | Ort |
|---|---|
| Import von `pgx` | Domain, Port, Use Case |
| Import eines Adapters derselben Seite | `driving/http`, `driven/natsstream` |
| Import von `port/inbound` | `driven/systemclock` |
| Import von `internal/bootstrap` | Domain, Port, Use Case, `driving/http` |
| Import einer anderen Schicht als Rohstring | Domain, Port, Use Case, `driving/http`, `driven/natsstream` |
| Import einer anderen Schicht hinter `;` im Block | Domain, Port, Use Case, `driving/http`, `driven/natsstream` |
| derselbe einzeilig | Domain, Port, Use Case |
| Import von `time` als Rohstring | Domain |
| `Now`, `Since`, `Until` über Alias und über Punkt-Import | Port, Use Case |
| `5 * time.Minute` | Use Case |
| Importe beider Adapter-Seiten und `time.Now()` (`composition_root`) | `internal/bootstrap`, `cmd`, `test/integration` |

Ein `;` am Zeilenende verdeckt den Import der nächsten Zeile nicht (Domain,
`wrong-direction`, Exit 1).

**Anhalten und Fortsetzung.** Die Probe „`time` hinter `;` in der Domain“
widersprach dem ersten Text zu §Grenze Punkt 3. Der Slice hielt an, der Architect
berichtigte den Text (`architect-verdict-acheck-grenze-punkt-3`), und die Arbeit
lief ohne Move nach `open/` weiter (Vorgabe des Auftraggebers).

**Fixrunde nach dem Review** (F-1, F-2). §Grenze Punkt 3 trägt die Schlussfassung
des Architect. Die Fälle, die sie neu nennt, am selben Aufbau gefahren (Port und
Use Case, wo nicht anders genannt):

| Aussage | Eingebaut | Ergebnis |
|---|---|---|
| Text je Zeile | `time.` und in der nächsten Zeile `Now()`, `Since(a)`, `Until(a)` | `gesamt: 0 Befund(e)`, Exit 0 |
| Muster nicht zusammenhängend | `time. Now()` | `gesamt: 0 Befund(e)`, Exit 0 |
| ohne Kommentare | die Muster in `//`, in `/* */` über zwei Zeilen und am Zeilenende; ebenso `"time"` in der Domain | `gesamt: 0 Befund(e)`, Exit 0 |
| Text enthält das Muster | `uptime.Now` ohne Import von `time` | `zz_probe.go:6: port-impurity: verbotenes Konstrukt: time.Now`, im Use Case `forbidden-construct`; Exit 1 |
| Text enthält das Muster | Literal `"nutzt time.Now hier"` | `zz_probe.go:3:` mit denselben Regeln, Exit 1 |
| Text enthält das Muster | Rohstring-Literal mit `"time"` im Text, Domain | `zz_probe.go:3: forbidden-construct: verbotenes Konstrukt: "time"`, Exit 1 |

„Jede Schreibweise“ und „jeder Text“ sind aus diesen Fällen **hergeleitet**
(übernommen aus dem Verdikt, §2).

### Closure

**Post-Push-Läufe am Stand `96ccc9c1`** (gemessen mit `gh api`): `ci`
51581381423 grün; `e2e` 51581381576 grün (PostgreSQL 17 und 18), beide im
ersten Versuch; `examples` 51581381511 im ersten Versuch rot im Kotlin-Job
159424002672, im zweiten grün (C# und Kotlin). Der rote Versuch brach beim
Image-Bau in `./gradlew --no-daemon help` ab, weil `repo.maven.apache.org` mit
HTTP 429 antwortete; ein Test lief nicht. Den Neustart deckt die Regel des
Nutzers für reine Netzfehler: einmal neu starten (übernommen vom Auftraggeber).

- **Was hat funktioniert:** Die Probe je Form fand den Fehler im vorgegebenen
  Text, bevor er committet war. Review und Verifikation fuhren die Aussagen des
  Vertrags mit eigenen Dateien nach.
- **Was ging anders als geplant:** Der Text zu §Grenze Punkt 3 brauchte drei
  Fassungen; erst die letzte nennt die Klasse und ihre Ursache statt einzelner
  Formen. Die Bedingung aus §4 für `in-progress` → `open` trat ein, und die
  Arbeit lief ohne Move weiter (F-4).
- **Befunde aus Review und Verifikation:**
  - F-1 (LOW, Umbruch nach `time.` ungemeldet und ungenannt) und F-2 (INFO,
    Fehlalarm an `uptime.Now`): beantwortet durch die Schlussfassung
    (`c67bc535`, `039eedda`), beide Fälle in der Verifikation nachgefahren.
  - F-3 (INFO, `internal/application/` außerhalb von `port/` und `usecase/` ist
    ohne Regel): angenommen. Dort liegt keine Go-Datei, der Lauf druckt an einer
    neuen den Abdeckungs-Hinweis, und §Grenze Punkt 1 des Vertrags nennt das.
    Wer dort ein Paket anlegt, gibt ihm eine Schicht in `.a-check.yml`.
  - F-4 (INFO, Rückführung ohne Move): zutreffend. Der Inhalt ging wie
    vorgeschrieben an den Architect; ausgeblieben ist nur der Move, auf Vorgabe
    des Auftraggebers. Kein Register-Eintrag: ein Einzelfall ohne Folge für das
    Ergebnis.
  - V-1 (INFO, §3 nannte zwei von drei Verdikten): in §3 berichtigt.
- **Steering-Loop-Eintrag:** geschärfte Regel: Kein Grün, das mehr verspricht als
  der Vertrag; jede neue oder geänderte Zusage oder Grenze ist an einem Fall
  gefahren. Auslöser: `slice-zitat-vergleich-werkzeug`,
  `slice-spec-festlegungen-doku-gates`, `slice-gate-werkzeug-acheck-v0-26-0` (3×)
  — liegt in `AGENTS.md §4`
- **Trigger-Audit:** ADR — für das Gate steht
  [`ADR-0166`](../../adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
  zur Umsetzung an, Adresse unter Folge-Slices. Carveout — keiner aktiv.
  Coverage-Gate — Endstufe 80. Hard Rule — nichts fällig.
- **Beobachtungs-Register (`../observations/`):**
  - `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open/`: verkörpert; Beleg
    `evidence/slice-acheck-wanduhr-verbot.md` ergänzt (F-1) — Zähler 4×. Der
    Ausgang bleibt: Das Verdikt nimmt unbekannte Formen als Rest an und
    begründet, warum kein Sensor möglich ist (dort §2 und §3).
  - `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot/`: Beleg
    `evidence/slice-acheck-wanduhr-verbot.md` ergänzt — Zähler 3×, **Schwelle
    erreicht**, offen. Die Entscheidung liegt beim Nutzer; die Vorlage steht in
    der `state.md`, die Frist ist die Closure von
    `slice-driving-adapter-outbound-trennung` (dort §2).
- **Folge-Slices:** `slice-driving-adapter-outbound-trennung`.
- **Risiken aus §6:** ein Risiko, *entfallen*; Begründung in §6.
- **Drei Paarungen** (nach dem `git mv` `3af89d3b` gemessen): Anker —
  [`AGENTS.md`](../../../../AGENTS.md) §4 trägt „seit
  slice-acheck-wanduhr-verbot“. Folge-Slice —
  `slice-driving-adapter-outbound-trennung` liegt in `open/`. Register — die zwei
  genannten Verzeichnisse existieren mit 4 und 3 Dateien unter `evidence/`. Kein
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

**Vorgelagert — offene Beobachtungen sichten:** Register am Stand `f02e5083`
nach a-check, Gate, Vertrag und Grenze durchgesehen; Zähler ist die Zahl der
Dateien unter `evidence/`:

- [`BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open`](../observations/BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open/observation.md)
  — 3×, Schwelle erreicht, Ausgang offen; Liefer-Punkt 2 behebt den dritten Fall,
  den Ausgang trägt die Bedingung in §2.
- [`BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger`](../observations/BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger/observation.md)
  — 3×, verkörpert; die Erweiterung hier trägt
  [`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md).
- [`BEO-PGC/werkzeugvertrag-zusage-ohne-testfall`](../observations/BEO-PGC/werkzeugvertrag-zusage-ohne-testfall/observation.md)
  — 1×, offen; Anlass für die Probe je Form in §6.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
