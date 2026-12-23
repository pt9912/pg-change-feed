# Slice e2e-abhilfe-erster-heartbeat: Abhilfe-Phasen urteilen nach dem ersten Heartbeat des neuen Prozesses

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

**Bezug:** [`LH-QA-POR-003`](../../../../spec/lastenheft.md) (Scope),
[`LH-FA-ADM-003`](../../../../spec/lastenheft.md) (der Fehlerzustand, den die
Prüfung liest),
[`ADR-0112`](../../adr/0112-transformationsform-deklarative-regeln-vor-persistenz.md)
Folgepflicht 5 und
[`ADR-0140`](../../adr/0140-routing-nichtanwendbarkeit-erreichbarkeit-und-abhilfe-grenze.md)
(die Abhilfe-Zusagen, die beide Phasen belegen; sie nennen keine Wartezeit und
keine Prüfform, der Slice bleibt im Wortlaut).

**Berührte Spec-Stellen:** —

**Verantwortlich:** pt9912 (Implementer-Agent im Auftrag).

**Autor:** Planner-Agent, direkt beauftragt. **Datum:** 2026-12-23.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Anlass:**
[`BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot`](../observations/BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/observation.md)
(2×). Die Phasen „Transformationen-“ und „Routing-Nichtanwendbarkeit und
Abhilfe“ in `tools/harness/run-integration-tests.sh` lesen `error_class` einmal
nach `applied`. Am Code gelesen (Stand `73c302cf`): den Fehlerzustand des
beendeten Prozesses löscht erst `UpsertHeartbeat`, und `runHeartbeat` schreibt
zum ersten Mal nach einem vollen Takt von 5 s; `healthy` und `applied` können
vorher vorliegen. Dass die roten Läufe daher rühren, ist **hergeleitet, nicht
gemessen**; ein echter zweiter Fehler ist nicht ausgeschlossen.

**Ziel:** Beide Phasen urteilen über den Fehlerzustand erst, wenn der neu
gestartete Prozess die Heartbeat-Zeile geschrieben hat, und ein Fehlschlag
druckt, was zur Unterscheidung fehlt: das Log des Feed-Containers seit dem
Neustart und die Heartbeat-Zeile.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Server-Code (`internal/`, `cmd/`) und Heartbeat-Takt** —
  Schicht-Abgrenzung: der Server verhält sich wie beschrieben, die Prüfung
  liest zu früh. Ein Heartbeat sofort beim Start wäre eine
  Verhaltensänderung für Betreiber.
- **Workflow-Änderungen (`.github/`)** — die Diagnose druckt der Runner in das
  Job-Log; `e2e.yml` braucht dafür nichts Neues.
- **Der Re-Evaluierungs-Trigger von
  [`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)**
  — anderer Vorgang, liegt beim Architect.
- **`awaitHeartbeatErrorClass` in `test/integration/integration_test.go`** —
  die umgekehrte Prüfform (wartet, bis `schema` steht) kann nach einem Neustart
  ebenfalls den Wert des Vorgängers lesen und dann zu früh **grün** werden
  (hergeleitet, kein Fall bekannt). Das ist ein anderer Fehler mit eigener
  Prüfung; er steht als Risiko in §6.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Prüfform (Liefer-Punkt 1).** Beide Phasen (drei Aufrufe: Transformation,
      Routing (b) und (c)) starten den Feed-Container über eine gemeinsame
      Funktion nach §3, die auf die erste Heartbeat-Zeile des neuen Prozesses
      wartet, höchstens 30 s, und bei jeder gesetzten `error_class` rot wird.
      Die bestehende Prüfung nach `applied` bleibt stehen.
- [x] **Diagnose (Liefer-Punkt 2).** Jeder Fehlschlag zwischen diesem Start und
      der wiedererschienenen Zeile druckt `heartbeat_at`, `error_class` und
      `error_code`, Zustand und Ausgang des Containers und sein Log seit dem
      Neustart; außerhalb dieses Fensters druckt `bf_fail` wie bisher nur die
      Meldung. Das gedruckte Log trägt kein Zugangsdatum (§3, am Log aus
      Beleg (b) geprüft).
- [x] **Bewusstes Brechen (Liefer-Punkt 3).** Die Belege (a) und (b) aus §3 sind
      auf einer Kopie außerhalb des Arbeitsbaums gefahren; Befehle, Exit-Codes
      und gedruckte Zeilen stehen in §7.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [x] `make test-integration` lokal vollständig, Exit 0 am Endstand des Runners;
      die dabei erzeugte `docs/user/e2e-abdeckung.md` ist mitcommittet.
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
| `tools/harness/run-integration-tests.sh` | update | gemeinsame Startfunktion neben den `bf_`-Hilfen, Diagnose in `bf_fail`, Aufruf in `rn_abhilfe` und in der Transformationsphase; zugleich die Testdatei ([`LH-QA-POR-003`](../../../../spec/lastenheft.md), Negative durch die Belege unten) |
| `harness/targets/test-integration.md` | update | die Absätze beider Abhilfe-Belege nennen, worauf der Runner wartet und was er im Fehlerfall druckt |
| `tools/harness/run-integration-tests.sh` (`cleanup`) | update, Nachzug des Implementers | ein Abbruch durch `set -e` (etwa eine fehlgeschlagene Datenbankabfrage oder `docker start`) läuft nicht über `bf_fail`; ohne den Aufruf im `cleanup`-Trap bliebe er entgegen Liefer-Punkt 2 ohne Diagnose. Beleg (d) in §7 |
| `docs/user/e2e-abdeckung.md` | erzeugt | die Spalte `Ort` nennt Runner-Zeilen; sie verschieben sich mit jeder Einfügung, die Datei schreibt nur `make test-integration` |

**Prüfform.** Der alte Prozess ist beendet, wenn die Phase den Container
startet; ab dann schreibt nur noch der neue Prozess die Zeile. Eine Änderung
von `heartbeat_at` gegenüber dem Wert vor dem Start ist deshalb der Beleg, dass
der gelesene Fehlerzustand von ihm stammt:

1. Bei beendetem Container `heartbeat_at` aus `cdc.heartbeat` lesen, dann
   `docker start`.
2. `heartbeat_at` und `error_class` in **einer** Anfrage lesen, bis
   `heartbeat_at` vom gelesenen Wert abweicht, höchstens 30 s. Danach entscheidet
   `error_class` derselben Zeile: leer heißt weiter, jede Klasse heißt rot.
   Ablauf der Frist heißt rot.
3. Erst dann `bf_await_healthy`, `bf_await_applied` und die bestehende Prüfung
   von `error_class`, danach die Prüfung der Zeile wie bisher.

**Warum sie nicht schwächer ist** (am Code gelesen, zu belegen durch (b)):

| Fall | Ausgang |
|---|---|
| Prozess endet mit einem zweiten Fehler vor seinem ersten Heartbeat | auch der Fehler-Upsert setzt `heartbeat_at`, aber mit Klasse: Schritt 2 rot. `Run` beendet den Heartbeat-Zug vor `reportFault`, der Fehlerzustand wird nicht überschrieben |
| zweiter Fehler nach dem ersten Heartbeat, vor dem Ende der Prüfungen | Klasse `schema`: die bestehende Prüfung nach `applied` in Schritt 3 liest ihn, rot. Eine andere Klasse bleibt an dieser Stelle grün; rot wird die Phase dann nur, wenn `healthy`, `applied` oder die Zeile ausbleibt. Einen Fehler nach den Prüfungen der Phase liest sie nicht. Beides gilt auch für die alte Prüfform |
| Prozess endet, ohne die Zeile zu schreiben | `heartbeat_at` bleibt stehen: Frist, rot |
| Wert des Vorgängers steht noch | Schritt 2 wartet; kein Urteil |

Warten auf „nicht mehr `schema`“ allein wäre im ersten Fall ebenfalls rot, aber
erst nach der Frist und ohne zu sagen, welcher Prozess den Wert schrieb. Schritt 2
steht vor `bf_await_healthy`, weil ein beim Start scheiternder Prozess sonst dort
mit einer Meldung über den Health-Status endet statt mit dem Fehlerzustand.

**Diagnose.** `bf_fail` druckt am Stand `73c302cf` nur seine Meldung. Die
Startfunktion setzt den Startzeitpunkt als Marke, `bf_fail` druckt bei gesetzter
Marke die Diagnose nach stderr, die Phase löscht die Marke nach der
wiedererschienenen Zeile. Ein Fehler beim Drucken ändert den Ausgang nicht. Der
`cleanup`-Trap räumt den Container erst nach `exit` ab.

**Zugangsdaten.** In beiden Phasen läuft der Container mit den Werten aus
`compose.yaml`: Wegwerf-Testwerte, die im Repo stehen. Der Runner druckt sein Log
in diesen Phasen bei fehlendem Sentinel heute schon. Die TLS-, Token- und
OTLP-Phasen mit eigenen Werten liegen außerhalb der Marke. Am Log aus Beleg (b)
prüft der Implementer mit `grep`, dass weder ein DSN mit Passwort noch einer der
Token-Werte aus `compose.yaml` vorkommt.

**Belege durch bewusstes Brechen**
(Baseline-Regelwerk `modul-11-verification.md` §Bewusstes Brechen für
DoD-Testbehauptungen). Kurzweg ohne den vollen Lauf: eine Kopie des Baums im
Scratchpad, deren Runner nur den Aufbau (Compose, Schema-Rollout, Quell-Tabellen,
Start bis `healthy`), die Funktionsblöcke `bf_`/`tf_`/`rt_`/`rn_` und Fall (b) der
Routing-Phase trägt. Fall (b) legt seine Tabelle selbst an und braucht keine
frühere Phase (gelesen; zu belegen durch einen grünen Lauf der Kopie ohne
Eingriff). Die Container-Namen sind fest: kein zweiter Runner gleichzeitig. Trägt
der Kurzweg nicht, laufen dieselben Eingriffe am vollen Runner der Kopie.

- **(a) Alter Wert steht noch.** Vor dem Start hält eine Sitzung
  (`bf_hold_start`) die Zeile in `cdc.process_heartbeat` 12 s mit
  `SELECT … FOR UPDATE`. Der erste Heartbeat wartet auf die Sperre, Lesen bleibt
  möglich, `healthy` kommt über das noch junge Alter der Zeile zustande.
  Erwartet: die alte Prüfform (Stand `73c302cf`) endet mit „ein zweiter
  schema-Fehler nach der Abhilfe“, die neue ist grün.
- **(b) Echter zweiter Fehler.** Vor dem Entfernen der Spalte wird eine zweite
  Routing-Regel auf `region` gesetzt (anderer Name, andere `order`). Die Abhilfe
  entfernt nur die erste, der neue Prozess endet an der zweiten. Erwartet: die
  neue Prüfform wird in Schritt 2 mit `error_class=schema` rot, und die Diagnose
  zeigt den Sentinel mit `PCF-E4005`.

**Fundstellen derselben Prüfform** (Suchlauf unten, jede Stelle im Runner
gelesen). Betroffen sind zwei: `ta_second_fault` und `rn_abhilfe`. Nicht
betroffen, weil kein Fehlerzustand eines Vorgängers stehen kann:

- zwei Prüfungen `error_class IS NULL` der Backfill-Phasen: der Prozess läuft
  durch, ein Neustart liegt nicht dazwischen;
- `error_class` bei angehaltenem Collector: gelesen mehr als 25 s nach dem
  Start, `ot_check` hat den gesetzten Fehlerzustand vorher gelöscht;
- `wal_stop_class` und `rn_expect_end`: sie erwarten die Klasse am bereits
  beendeten Prozess.

**Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13; bewegt werden die
Prüfform, ihre Beschreibung und die Runner-Zeilen). Suchraum: ganzer Baum ohne
`docs/reviews`, `done/`, `observations/` und `.harness/baseline` (Records und
vendored Baseline). Gemessen am Parent `73c302cf`:

```suchlauf
73c302cf 15 -n -E 'SELECT .*error_class.* FROM cdc\.(process_)?heartbeat' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
73c302cf 2 -n -E 'FROM cdc\.(process_)?heartbeat .*error_class IS NULL' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
73c302cf 6 -n -E 'rn_abhilfe|ta_second_fault' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
73c302cf 11 -n -E 'zweite[nr]? .?schema.?-Fehler' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
73c302cf 59 -n -E 'run-integration-tests\.sh:[0-9]' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

Zeile 1: fünf der 15 Treffer stehen im Runner, zwei in
`test/integration/integration_test.go`, die übrigen acht in Handbuch,
Adapter-Test, Server-Abfrage und Rollout-Test. Zeile 5 trifft nur
`docs/user/e2e-abdeckung.md`.

Stand `diff` (gemessen mit `make suchlauf-nachmessen` am Endstand des
Implementers):

```suchlauf
diff 17 -n -E 'SELECT .*error_class.* FROM cdc\.(process_)?heartbeat' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 2 -n -E 'FROM cdc\.(process_)?heartbeat .*error_class IS NULL' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 6 -n -E 'rn_abhilfe|ta_second_fault' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 11 -n -E 'zweite[nr]? .?schema.?-Fehler' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 59 -n -E 'run-integration-tests\.sh:[0-9]' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
73c302cf 0 -n -E 'bf_restart_after_fault|bf_diagnose' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 10 -n -E 'bf_restart_after_fault|bf_diagnose' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

Gefunden und nachgezogen: `harness/targets/test-integration.md` (beide
Abhilfe-Absätze) und die Spalte `Ort` in `docs/user/e2e-abdeckung.md`. Zeile 1
wächst um die zwei neuen Abfragen des Runners (Startfunktion, Diagnose). Gefunden
und unverändert richtig: die Beschreibungen „ohne zweiten `schema`-Fehler“ in
[`ADR-0140`](../../adr/0140-routing-nichtanwendbarkeit-erreichbarkeit-und-abhilfe-grenze.md),
in der Abdeckungstabelle und in den Kopf- und Ausgabezeilen des Runners; die
Zusage ist dieselbe. Nicht gefunden: ein Träger außerhalb von
`docs/user/e2e-abdeckung.md`, der eine Zeilennummer des Runners nennt, und ein
Träger, der die einmalige Prüfung nach `applied` als einzige Prüfung beschreibt.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen anderen Slice
(WIP-Limit 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die
  Prüfform verlangt Änderungen an mehr Phasen als den zwei genannten.
- `in-progress` → `open` (blockiert — Carveout?): die Diagnose zeigt einen
  echten zweiten Fehler des neuen Prozesses. Dann liegt die Ursache im Server,
  und die Behebung ist ein eigener Slice.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, der Post-Push-Lauf `e2e` am Stand der Runner-Änderung ist gelesen und auf
beiden Legs (PostgreSQL 17 und 18) im ersten Versuch grün, und §7 trägt einen
Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Der gehostete Lauf ist lokal nicht belegt:** beide PostgreSQL-Legs zeigt erst
  `e2e` nach dem Push. — **Ausgang:** *entfallen* — `e2e`-Lauf 51415528931 am
  Stand `8f5b2d22` ist im ersten Versuch mit PostgreSQL 17 und 18 grün (§7).
- **Die Ursache bleibt hergeleitet:** Beleg (a) zeigt, dass die alte Prüfform an
  einem stehenden alten Wert rot wird, nicht, dass die beiden CI-Läufe daran
  scheiterten. Ein grüner Lauf beweist es auch nicht; tritt der Fehler wieder
  auf, unterscheidet ihn die Diagnose. — **Ausgang:** *weiter offen* → Register
  [`BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot`](../observations/BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/observation.md).
- **`awaitHeartbeatErrorClass` kann nach einem Neustart den Wert des Vorgängers
  als Beleg nehmen** (§1; betroffen wären
  `TestE2ESchemaChangeIncompatibleTypeChange` und
  `TestE2ETransformationRuleNotApplicableEndsCaptureWithSchemaClass`, denen je
  ein Neustart nach einem `schema`-Ende vorausgeht). — **Ausgang:** *weiter
  offen* → Register
  [`BEO-PGC/e2e-fehlerklasse-des-vorgaengers-als-beleg`](../observations/BEO-PGC/e2e-fehlerklasse-des-vorgaengers-als-beleg/observation.md).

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

**Post-Push-Läufe am Stand `8f5b2d22`** (gemessen über die GitHub-API, je
Versuch 1): `e2e` 51415528931 grün mit PostgreSQL 17 (Job 158870452237) und 18
(Job 158870452726), beide Abhilfe-Phasen in beiden Job-Logs „belegt“, keine Zeile
der Diagnose; `ci` 51415529038 und `examples` 51415528766 grün.

- **Was hat funktioniert:** Beleg (a) stellt den hergeleiteten Mechanismus gezielt
  her: am selben Eingriff ist die alte Prüfform rot und die neue grün. Beleg (b)
  zeigt, dass ein echter zweiter Fehler rot bleibt. Der Verifier hat beide
  wiederholt.
- **Was ging anders als geplant:** Ein Abbruch durch `set -e` läuft nicht über
  `bf_fail`, was der Plan nicht vorsah; die Diagnose hängt deshalb auch am
  `cleanup`-Trap (§3).
  Review F-1 bis F-3 und Verifikation V-1 betreffen nur diesen Plan und sind
  darin berichtigt.
- **Steering-Loop-Eintrag:** benannte Lücke, nicht verkörpert: `error_class` in
  `cdc.heartbeat` überlebt einen Neustart bis zum ersten Heartbeat des neuen
  Prozesses. Wer den Fehlerzustand nach einem Neustart prüft, bindet ihn zuerst an
  ein geändertes `heartbeat_at`; sonst kann die Prüfung falsch rot oder falsch grün
  werden. Der Runner tut das in den drei Abhilfe-Aufrufen,
  `awaitHeartbeatErrorClass` nicht.
- **Beobachtungs-Register (`../observations/`):**
  - `BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/`: nur `state.md`
    fortgeschrieben. Der Fehler trat nicht erneut auf, deshalb kein Beleg —
    Zähler bleibt 2×, offen.
  - `BEO-PGC/e2e-fehlerklasse-des-vorgaengers-als-beleg/`: neu angelegt mit Beleg
    `evidence/slice-e2e-abhilfe-erster-heartbeat.md` — Zähler 1×, offen.
  - Unter dem Deckel, ohne Datei (vor dem Merge gefunden, höchstens LOW,
    Träger-Typ Slice-Plan): Review F-1 (LOW) und F-2 (INFO) in
    `BEO-PGC/beleg-befehl-traegt-seinen-satz-nicht` (26×), Review F-3 und
    Verifikation V-1 (INFO) in
    `BEO-PGC/dod-begruendung-unzutreffende-tatsachenbehauptung` (13×).
- **Folge-Slices:** keiner.
- **Risiken aus §6:** drei Risiken, je ein Ausgang: eines *entfallen*, zwei
  *weiter offen* (Register); Belege in §6.
- **Drei Paarungen** (nach dem `git mv` `98466c28` gemessen): Anker — kein Feld
  `liegt in`, kein Gegenstand. Folge-Slice — keiner genannt. Register — die vier
  genannten Verzeichnisse existieren mit 2, 1, 26 und 13 Dateien unter
  `evidence/`. Kein Verweis auf den alten Pfad (`git grep` nach dem Slice-Namen
  unter `in-progress/`: kein Treffer am Stand `98466c28`). Ergebnis: getragen.

### Belege des Implementers (2026-12-23)

Alle Läufe am lokalen Image `:dev` aus `make image` (Exit 0) am Stand
`0803f6a3`, PostgreSQL 18 (Default der `compose.yaml`), nacheinander, auf einem
Klon des Repos außerhalb des Arbeitsbaums. Der Kurzweg trägt: `kurz-alt.sh` ist
der Runner am Stand `73c302cf`, `kurz-neu.sh` der geänderte, je gekürzt auf
Aufbau, Funktionsblöcke und Fall (b) wie in §3. Aufruf je Lauf
`bash tools/harness/<Skript> > <Log> 2>&1`, der Exit-Code ist direkt danach
gelesen. Nach diesen Läufen änderte sich am Runner nur der Kommentar über
`bf_restart_after_fault`.

| Lauf | Eingriff | erwartet | Exit | Laufzeit |
|---|---|---|---|---|
| `kurz-alt.sh` | keiner | grün | 0 | 47 s |
| `kurz-neu.sh` | keiner | grün | 0 | 50 s |
| (a) alte Prüfform | Sperre 12 s auf die Zeile vor `docker start` | rot | 1 | 51 s |
| (a) neue Prüfform | derselbe | grün | 0 | 47 s |
| (b) neue Prüfform | zweite Routing-Regel auf `region` | rot in Schritt 2 | 1 | 36 s |
| (c) neue Prüfform, zusätzlich | `docker kill` direkt nach `docker start` | rot nach der Frist | 1 | 71 s |
| (d) neue Prüfform, zusätzlich | `SELECT 1/0` nach dem ersten Heartbeat (Abbruch durch `set -e`) | rot mit Diagnose | 1 | 40 s |

**(a)** Eingriff in `rn_abhilfe` nach der Prüfung auf `pending`; der Lauf wartet,
bis die Sitzung in `pg_sleep` steht:

```text
bf_hold_start beleg_a "BEGIN; SELECT 1 FROM cdc.process_heartbeat WHERE source_id = 'src-e2e' FOR UPDATE; SELECT pg_sleep(12); COMMIT;"
```

Alte Prüfform (Sperre 18:18:41, `applied` gelesen 18:18:47, Zeile unverändert
`18:18:39.7652+00|schema`):

```text
run-integration-tests: Routing-Nichtanwendbarkeit und Abhilfe (b) — ein zweiter schema-Fehler nach der Abhilfe (error_class=schema)
```

Neue Prüfform (Sperre 18:19:23, `applied` gelesen 18:19:35, Zeile
`18:19:34.698982+00` ohne Klasse): `KURZWEG: Fall (b) abgeschlossen`.

**(b)** Eingriff nach dem Setzen der ersten Regel:

```text
rt_set "$RN_B_TABLE" eu_orders_zwei '{"target":"eu2","order":20,"when":{"column":"region","equals":"us"}}' "$RN_PHASE (b)"
```

Gedruckt (gekürzt um die Startzeilen des Logs):

```text
run-integration-tests: Routing-Nichtanwendbarkeit und Abhilfe (b) — Neustart nach der Abhilfe — die erste Heartbeat-Zeile des neu gestarteten Prozesses trägt einen Fehlerzustand (error_class=schema)
run-integration-tests: Diagnose — Neustart des Feed-Containers um 2026-12-23T18:20:58.398389242Z
run-integration-tests: Diagnose — Heartbeat-Zeile: heartbeat_at=2026-12-23 18:20:58.86861+00 error_class=schema error_code=PCF-E4005
run-integration-tests: Diagnose — Container: Zustand=exited Ausgang=1
pg-change-feed: Fehlerklasse schema [PCF-E4005]: Routing-Regel auf die Änderung nicht anwendbar: Regel "eu_orders_zwei" an public.feed_e2e_route_nb: Spalte der Routing-Regel fehlt in den Spalten der Änderung: region
run-integration-tests: Diagnose — Ende des Logs
```

Ein erster Versuch mit derselben Bedingung (`equals: eu`) kam nicht bis zum
Neustart: der Server lehnte die zweite Regel ab (`PCF-E8031`, Exit 1). Er belegt
nebenbei, dass `bf_fail` außerhalb des Fensters nur seine Meldung druckt.

**(c)** `… der neu gestartete Prozess schrieb innerhalb von 30 s keine
Heartbeat-Zeile (heartbeat_at=2026-12-23 18:21:37.943854+00 unverändert)`,
Diagnose mit `Zustand=exited Ausgang=137`. **(d)** `ERROR:  division by zero`,
danach die Diagnose mit `error_class=NULL` und `Zustand=running`. Jeder der drei
roten Läufe (b), (c), (d) druckte die Diagnose genau einmal.

**Voller Lauf** am Endstand des Runners: `make test-integration`, Exit 0, etwa
26 min. Beide Abhilfe-Phasen (drei Aufrufe der Startfunktion) sind „belegt“, die
Diagnose steht 0-mal im Log (`grep -c 'run-integration-tests: Diagnose — '`),
letzte Zeile: `run-integration-tests: Lauf
abgeschlossen — E2E-Abdeckungstabelle aus 21 Go-Zeilen und 59 Bash-Zeilen`. In
`docs/user/e2e-abdeckung.md` änderten sich genau die 59 Runner-Zeilen, und zwar
nur in der Zeilennummer (alter und neuer Stand ohne sie mit `cmp` gleich).

**Zugangsdaten.** `grep -c -i -E` auf den Diagnose-Ausgaben von (b), (c) und (d)
liefert je 0 für `postgres://`, `postgres:postgres`, `password`,
`e2e-reader-token`, `e2e-admin-token`, `e2e-nats-stream-token` und
`://[^ /]*:[^ @]*@`.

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
führt.

**Vorgelagert — offene Beobachtungen sichten:** Register am Parent `73c302cf`
nach Einträgen zum Integrationsrunner durchgegangen; Zähler ist die Zahl der
Dateien unter `evidence/`:

- [`BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot`](../observations/BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/observation.md)
  — 2×, offen: der Anlass. Die Behebung ist kein drittes Auftreten.
- [`BEO-PGC/runner-zaehler-ohne-gefahrene-mutation`](../observations/BEO-PGC/runner-zaehler-ohne-gefahrene-mutation/observation.md)
  — 1×, offen. Liefer-Punkt 3 fährt die Belege, statt sie herzuleiten.
- [`BEO-PGC/test-integration-retention-timing-flake`](../observations/BEO-PGC/test-integration-retention-timing-flake/observation.md)
  — 5×, verkörpert; betrifft eine andere Phase.
- [`BEO-PGC/github-actions-unverifizierbar-lokal`](../observations/BEO-PGC/github-actions-unverifizierbar-lokal/observation.md)
  — 9×, verkörpert in [`AGENTS.md`](../../../../AGENTS.md) §3.10; der
  Post-Push-Lauf ist Closure-Bedingung (§5).

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
