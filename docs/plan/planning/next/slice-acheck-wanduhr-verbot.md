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

- [ ] **Regel (Liefer-Punkt 1).** `.a-check.yml` trägt den Block aus §3.
      `make a-check` am Bestand Exit 0 mit `gesamt: 0 Befund(e)`; auf einer Kopie im
      Scratchpad wird je ein Verstoß in Domain, Ports und Use Case rot gesehen.
- [ ] **Vertrag und Index (Liefer-Punkt 2).** `harness/sensors/a-check.md`
      (§Vertrag, §Grenze Punkt 3, §Bindung) und die Zeile `make a-check` in
      `harness/README.md` §Sensors tragen die Texte aus §3.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [ ] `make gates` Exit 0 (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9).
- [ ] **Bedingung vor der Closure — Ausgang für**
      `BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open` (3×): Der Architect weist
      ihn zu; die Vorlage steht in der `state.md` des Eintrags. Kein Liefer-Punkt
      und keine Bedingung für den Start.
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
| `.a-check.yml` | update | Block `forbidden_constructs` ([`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) Entscheidung 2) |
| `harness/sensors/a-check.md` | update | §Vertrag, §Grenze Punkt 3, §Bindung |
| `harness/README.md` §Sensors | update | Zeile `make a-check`: Vertrag und Bindung |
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

   §Grenze Punkt 3 wird ersetzt durch:

```text
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Seite; ein Driven Adapter, der
   einen Inbound Port importiert; ein Import von `internal/bootstrap`; ein
   Wanduhr-Aufruf über einen Alias von `time` in Ports oder Use Cases; ein
   Import in Rohstring-Form oder hinter `;` im Import-Block. Diese Fälle
   bleiben Review-Prüfpflicht. Umgekehrt meldet das Wanduhr-Verbot in der
   Domain auch ein Zeichenketten-Literal `"time"` ohne Import.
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
```

  Außerhalb von `Accepted` ADRs stehen alle Treffer in
  `harness/sensors/a-check.md` und `harness/README.md`. Der Implementer ergänzt
  die `diff`-Zeilen.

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
  eine Probe je Form. — **Ausgang:** offen bis Closure.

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
