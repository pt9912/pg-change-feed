# Slice pin-hebung-d-migrate-v1-18-1: d-migrate von 1.7.1 auf 1.18.1 heben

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

**Bezug:** [`LH-QA-OPS-005`](../../../../spec/lastenheft.md),
[`LH-QA-POR-003`](../../../../spec/lastenheft.md) (Scope),
[`ADR-0043`](../../adr/0043-schemamigrationen-mit-d-migrate.md)
(d-migrate als Migrationswerkzeug, Nacharbeit),
[`ADR-0114`](../../adr/0114-schema-rollout-vorlauf-view-signatur.md) und
[`ADR-0125`](../../adr/0125-transformationen-parametertyp-regelform-json.md)
(Re-Evaluierungs-Trigger hängen am Verhalten von d-migrate),
[`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Index-Digest als Pin-Form).

**Berührte Spec-Stellen:** — (die ausgerollte Schema-Form bleibt gleich; das
belegt Liefer-Punkt 2).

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

**Ausgangslage (vom Planner am 2026-12-24 gemessen):** Der Pin meldet
`d-migrate version 1.7.1`, `:latest` `d-migrate version 1.18.1`
(`docker run --rm --network none <image> --version`). Dazwischen liegen 20
Releases (`gh release list -R pt9912/d-migrate`, 1.8.0 bis 1.18.1). Vorab-Lauf am
Baum `a081ed6f` mit `D_MIGRATE_IMAGE` auf dem neuen Digest: `make
schema-validate` Exit 0, 0 Warnungen; `bash
tools/harness/run-schema-rollout-guard-test.sh` Exit 0, alle sechs Läufe. Er ist
kein Beleg für diesen Slice.

**Ziel:** `make schema-rollout` läuft mit d-migrate 1.18.1, rollt dieselbe
Schema-Form aus wie 1.7.1 und trägt eine mit 1.7.1 angelegte Datenbank ohne
Drift weiter.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Rückbau von Nacharbeit oder Vorlauf** (`tools/schema/nacharbeit-*.sql`,
  View-Signatur-Vorlauf, Parametertyp `json`), auch wenn 1.18.1 ihn möglich
  macht — das ist eine Entscheidung des Architect (Folge-ADR); dieser Slice
  liefert ihm nur die Messung.
- **Neue Möglichkeiten von d-migrate** (`values_constraint`, `type: equality`) —
  eine Schema-Änderung, kein Pin-Wechsel.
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

- [ ] **Versionsdurchgang (Liefer-Punkt 1).** Vor dem Pin-Commit steht in §3 je
      übersprungener Version „betrifft das Repo nicht“ oder die Änderung mit
      ihrer Folge (Release-Notizen, nur PostgreSQL-Pfad von `schema validate`,
      `schema migrate` und Report-Form). Dazu je Trigger aus
      [`ADR-0114`](../../adr/0114-schema-rollout-vorlauf-view-signatur.md) (a) und
      [`ADR-0125`](../../adr/0125-transformationen-parametertyp-regelform-json.md)
      die Messung mit 1.18.1: eingetreten oder nicht. Ein eingetretener Trigger
      geht als Vorlage an den Architect und hält die Hebung nicht auf, solange
      Vorlauf und Nacharbeit weiter funktionieren.
- [ ] **Vergleich alt gegen neu (Liefer-Punkt 2).** (a) Zwei frische
      Datenbanken, mit 1.7.1 und mit 1.18.1 ausgerollt, haben denselben
      `pg_dump --schema-only` des CDC-Schemas; `plan.yaml` und `down.sql` sind
      verglichen, jede Abweichung ist benannt. (b) Eine mit 1.7.1 ausgerollte
      Datenbank nimmt den Rollout mit 1.18.1 zweimal an (Exit 0) und trägt
      danach denselben Dump und ihre Zeilen.
- [ ] **Hebung und Belege (Liefer-Punkt 3).** Beide Fundstellen tragen den neuen
      Digest, `make pin-stale-dmigrate` druckt `OK`, und die Läufe aus §3 enden
      am Stand der Hebung mit Exit 0 (Befehl, Exit-Code, gedruckte Zeile in §7).

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [ ] `make gates` grün (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9).
- [ ] Post-Push-Läufe `ci`, `e2e` (PostgreSQL 17 und 18) und `examples` am
      gepushten Stand grün und mit Laufnummer in §7 gelesen.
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
| `Makefile` (`D_MIGRATE_IMAGE`), `tools/bench-lib.sh` | update | neuer Index-Digest, die zwei Fundstellen |
| `tools/schema/schema.yaml`, `tools/schema/nacharbeit-administration.sql` | update, nur falls gemessen | fünf Kommentare nennen das Verhalten von „d-migrate 1.3.1“; widerlegt die Messung aus Liefer-Punkt 1 einen davon, wird er nachgezogen, sonst bleibt er |
| `tools/schema/rolloutguard/` | keine erwartet | liest den Plan-Report; ändert sich dessen Form, greift §4 |
| Testdateien | keine | bestehende Läufe sind der Beleg ([`LH-QA-OPS-005`](../../../../spec/lastenheft.md)) |

**Wert** (übernommen aus dem Lauf des Auftraggebers; der Implementer misst neu —
ist `:latest` inzwischen eine spätere Version, gehört sie in den Durchgang):

```text
ghcr.io/pt9912/d-migrate  1.7.1 -> 1.18.1  sha256:4e28fccc20b29560a0eb6e89f0df45ec466be8d6bbdc307f3c5092df047ae6eb
```

**Kandidaten für den Versionsdurchgang** (vom Planner in den Release-Notizen
gelesen, ungeprüft gegen das Repo): 1.9.0 Fingerabdruck `v18` — Rollback-Artefakte
aus 1.7.1 werden abgewiesen; 1.11.1, 1.12.1, 1.12.2 und 1.13.0 ändern Lesen und
Planen von `CHECK`-Constraints; 1.17.0 meldet unbekannte Schlüssel in der
Schemadatei und schreibt Referenzaktionen an Fremdschlüsseln.

**Läufe an der Hebung:** `make schema-validate`; `bash
tools/harness/run-schema-rollout-guard-test.sh`; `make test-store`, danach `make
test-replication`; `make image`, `make test-integration`; `make example-demo-up`
und `make example-demo-down`; `bash tools/bench-batch-vs-single.sh` (die Kopie in
`tools/bench-lib.sh`).

- **Bricht ein Lauf oder weicht der Dump ab:** der Pin bleibt auf 1.7.1, weder
  Schema noch Wache noch Test wird angepasst. Der Befund geht an den Planner; ist
  es ein Fehler in d-migrate, wird er dort gemeldet, und der Slice geht nach §4
  zurück. Eine Zwischenversion ist zulässig, wenn sie alle Läufe besteht und §7
  sie begründet.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), ganzer Baum ohne
  Records und vendored Baseline, gemessen am Parent `a081ed6f`:

```suchlauf
a081ed6f 2 -n -E 'af9d3eb323a6' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 9 -n -E 'd-migrate 1\.[0-9]+\.[0-9]+' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  Die neun Versionsnennungen sind vier in `Accepted` ADRs (Bestand) und fünf in
  `tools/schema/`. Der Implementer ergänzt die `diff`-Zeilen.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen Slice (WIP-Limit
1) und `slice-pin-digests-aktualisieren-2026-12` liegt in `done/` — der Vergleich
läuft dann gegen das gehobene PostgreSQL, und ein Bruch gehört eindeutig zu
d-migrate.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Hebung verlangt
  eine Änderung an Schema, Nacharbeit oder `rolloutguard`.
- `in-progress` → `open` (blockiert — Carveout?): keine Version nach 1.7.1
  besteht alle Läufe. Kein Carveout, weil kein Gate rot ist.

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

- **Ein Betreiber hält ein Rollback-Artefakt aus 1.7.1:** laut Release-Notiz
  weist 1.18.1 es ab. Der Implementer misst es und meldet, ob
  `harness/targets/schema-rollout.md` oder das Handbuch einen Satz braucht. —
  **Ausgang:** offen bis Closure.
- **Der Vergleich deckt nur das heutige Schema:** eine Änderungsart, die das
  Repo heute nicht ausrollt, bleibt ungemessen. — **Ausgang:** offen bis Closure.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Stand
`a081ed6f` durchgegangen; Zähler ist die Zahl der Dateien unter `evidence/`:

- [`BEO-PGC/d-migrate-nacharbeit`](../observations/BEO-PGC/d-migrate-nacharbeit/observation.md)
  — 8×, verkörpert; die Objektklassen dort sind die Prüfliste für Liefer-Punkt 1.
- [`BEO-PGC/schema-rollout-fremdobjekte`](../observations/BEO-PGC/schema-rollout-fremdobjekte/observation.md)
  — Läufe 6a und 6b des Guard-Tests decken die Klasse.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
