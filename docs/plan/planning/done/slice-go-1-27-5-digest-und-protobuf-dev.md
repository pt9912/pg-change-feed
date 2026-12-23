# Slice go-1-27-5-digest-und-protobuf-dev: Go-Basis-Images auf 1.27.5 heben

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

**Bezug:** [`LH-QA-POR-001`](../../../../spec/lastenheft.md),
[`LH-QA-POR-003`](../../../../spec/lastenheft.md) (Scope),
[`ADR-0051`](../../adr/0051-cicd-pipeline-github-actions.md) Entscheidung 6
(CVE-Scan, advisory) und 7 (Upstream-Pin-Freshness),
[`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Index-Digest als Pin-Form),
[`ADR-0084`](../../adr/0084-sync-gate-fuer-generierte-artefakte.md)
(`make generated-sync`, gepinnter Generator).

**Berührte Spec-Stellen:** — (gemessen: das Muster aus §3 trifft am Parent
keine Datei unter `spec/`).

**Verantwortlich:** pt9912 (Implementer-Agent im Auftrag).

**Autor:** Planner-Agent, direkt beauftragt. **Datum:** 2026-12-23.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Anlass (übernommen vom Auftraggeber, hier nicht nachgemessen):** der
nächtliche Workflow `image-scan` (`make image-cve`, Lauf `51302725060`,
2026-12-23) meldet im veröffentlichten `:latest` 13 HIGH-Funde: 9 in der
Go-stdlib 1.27.1, 3 in `golang.org/x/net`, 1 in `klauspost/compress`.

**Ziel:** Beide Go-Basis-Images stehen auf dem Index-Digest von Go 1.27.5 (Tags
unverändert), `protobuf-dev` steht auf der in Alpine 3.25 verfügbaren Revision,
und das lokal gebaute Image trägt keinen CRITICAL/HIGH-Fund der Go-stdlib mehr.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Die Dependabot-PRs #12, #14, #16, #17 und #18** — anderer Vorgang: der
  Hauptlauf mergt sie separat. #16 und #17 beheben die vier Funde außerhalb der
  stdlib; dieser Slice behauptet deshalb nur die stdlib-Hälfte.
- **Die übrigen `DRIFT`-Befunde von `make pin-stale-all`** — sie tragen keinen
  der 13 Funde; je Pin ist ein eigener Vergleichslauf nötig.
- **Kurs-Baseline v7.2.0 und d-check v0.94.0** — Arbeit am Werkzeug, nicht am
  ausgelieferten Image; neue Regeln oder Befunde hielten die Sicherheits-Hebung
  auf.
- **Der Server-Release v0.7.1** — folgt danach als eigener Vorgang (vom Nutzer
  freigegeben). Erst er ersetzt `:latest`; bis dahin bleibt `image-scan` rot.
- **Alte Werte in `Accepted` ADRs, `docs/reviews/`, `done/` und
  `observations/`** — Bestand, er nennt den Stand seiner Messung
  ([`AGENTS.md`](../../../../AGENTS.md) §3.5), darunter `protobuf-dev=31.1-r1`
  in [`ADR-0084`](../../adr/0084-sync-gate-fuer-generierte-artefakte.md)
  §Kontext (2). Ihre §Entscheidung verlangt den **gepinnten** Generator und
  nennt keine Version (gelesen); die Hebung bleibt im Wortlaut.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Hebung und Nachzug (Liefer-Punkt 1).** Alle Träger aus §3 sind gehoben;
      `make image-stale` und `make pin-stale-race` drucken für beide Go-Images
      `OK`; der `diff`-Suchlauf aus §3 lässt nur
      [`ADR-0084`](../../adr/0084-sync-gate-fuer-generierte-artefakte.md) stehen.
- [x] **Belege (Liefer-Punkt 2).** Am Stand des Slice enden mit Exit 0:
      `make generated-sync` (Erzeugnis byte-gleich, kein neuer `*.pb.go`-Stand),
      `make test`, `make test-store`, `make test-replication`,
      `make test-notify`, `make image` und der Bau aus `examples/Dockerfile`.
      Trivy (`TRIVY_IMAGE` aus dem `Makefile`, CRITICAL/HIGH) meldet gegen das
      lokal gebaute Image keinen Fund der Go-stdlib; Befehl und gedruckte
      Zeilen stehen in §7.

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
| `Dockerfile` (Stufe `deps`), `Makefile` (`TOOLCHAIN_IMAGE`), `examples/Dockerfile`, `tools/harness/ci-matrix-abdeckung.sh`, `tools/harness/lib-github-api.sh`, `tools/harness/run-integration-tests.sh`, `tools/harness/run-notify-tests.sh`, `tools/harness/run-replication-tests.sh`, `tools/harness/run-store-tests.sh` | update | neuer Index-Digest von `golang:1.27-alpine`, neun Fundstellen |
| `Dockerfile` (Stufe `proto`) | update | `protobuf-dev=31.1-r1` → `31.1-r4` |
| `harness/sensors/generated-sync.md` §Sperren | update | nennt die `protobuf-dev`-Revision |
| `Makefile` (`TOOLCHAIN_RACE_IMAGE`) | update | neuer Index-Digest von `golang:1.27` |
| `Makefile` (Kommentar über `TOOLCHAIN_RACE_IMAGE`) | update | nennt `go1.27.1`; der neue Wert ist mit `go version` in beiden Images zu messen |
| Testdateien | keine | kein Verhalten ändert sich; die bestehenden Tests sind der Beleg |

**Werte** (übernommen aus der Messung des Hauptlaufs, 2026-12-23; der
Implementer vergleicht sie mit der `aktuell`-Spalte von `make image-stale` und
`make pin-stale-race` und nimmt bei Abweichung den gedruckten Wert):

```text
golang:1.27-alpine  alt sha256:8a5910f31396cd4d89662f56c68b3ae31d374308270a1c3bd96672ee5ed43414
                    neu sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa
                    (GOLANG_VERSION=1.27.5, Alpine 3.24.2 -> 3.25.1)
golang:1.27         alt sha256:e0174e51e81218523251d85d248a90d24c3d5e81543b4f07a5d66229397db190
                    neu sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a
```

**Vorab-Lauf (übernommen, kein Beleg für diesen Slice):** der Hauptlauf fuhr die
Hebung in einer Kopie, die **zusätzlich** die Go-Updates der PRs #12, #14, #16,
#17 und #18 trug. Dort endeten `make gates` (Coverage 84.20 %), `make test`,
`make test-store`, `make test-replication` und `make test-notify` mit Exit 0
(PostgreSQL 18), das Protobuf-Erzeugnis blieb byte-gleich, und Trivy meldete 0
CRITICAL/HIGH. `protobuf-dev=31.1-r1` fehlt in Alpine 3.25; `make
generated-sync` wird damit rot. `make test-integration` lief nicht.

- **Commits:** der Alpine-Digest, `protobuf-dev` und `generated-sync.md` in
  **einem** Commit, weil `make generated-sync` dazwischen rot wäre; der
  `golang:1.27`-Digest samt Kommentar in einem zweiten. Beide Messages nennen
  [`ADR-0051`](../../adr/0051-cicd-pipeline-github-actions.md).
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13; bewegt werden die
  zwei Digests, die Go-Patch-Version und die `protobuf-dev`-Revision). Suchraum:
  ganzer Baum ohne `docs/reviews`, `done/`, `observations/` und
  `.harness/baseline` (Records und vendored Baseline). Gemessen am Parent
  `9aeecbf6`:

```suchlauf
9aeecbf6 14 -n -E '8a5910f31396|e0174e51e812|protobuf-dev=31\.1-r1|go1\.27\.1' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
9aeecbf6 9 -n -E '8a5910f31396' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
9aeecbf6 1 -n -E 'e0174e51e812' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
9aeecbf6 3 -n -E 'protobuf-dev' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
9aeecbf6 1 -n -E 'go1\.27\.|Go 1\.27\.|golang:1\.27\.' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
9aeecbf6 0 -n -E 'Alpine 3\.24|alpine3\.24' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  Gemessen am Stand des Slice (Arbeitsbaum über `2e90eca3`), derselbe Suchraum;
  die Zeilen vier, fünf und sieben zählen die neuen Werte:

```suchlauf
diff 1 -n -E '8a5910f31396|e0174e51e812|protobuf-dev=31\.1-r1|go1\.27\.1' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E '8a5910f31396' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'e0174e51e812' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 9 -n -E '8a75a689dd0c' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E '3e9fdd830830' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 3 -n -E 'protobuf-dev' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 2 -n -E 'protobuf-dev=31\.1-r4' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E 'go1\.27\.|Go 1\.27\.|golang:1\.27\.' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'Alpine 3\.24|alpine3\.24' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  **Gefunden:** der eine verbliebene Altwert ist `protobuf-dev=31.1-r1` in
  [`ADR-0084`](../../adr/0084-sync-gate-fuer-generierte-artefakte.md)
  §Kontext (2), Bestand nach §1. Die Go-Patch-Version steht nur im Kommentar
  über `TOOLCHAIN_RACE_IMAGE` und nennt `go1.27.5`. **Nicht gefunden:** kein
  Träger der zwei alten Digests, keiner, der Alpine 3.24 nennt, und keine Stelle unter `spec/`, `docs/user/` oder `.github/`, die einen der bewegten
  Werte führt.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen anderen Slice
(WIP-Limit 1). Die Dependabot-PRs sind keine Voraussetzung.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Hebung
  verlangt eine Änderung an Go-Quelltext oder am Protobuf-Erzeugnis.
- `in-progress` → `open` (blockiert — Carveout?): einer der neuen Digests oder
  `protobuf-dev=31.1-r4` ist nicht beziehbar.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, die Post-Push-Läufe `ci` und `e2e` (beide PostgreSQL-Legs) sind gelesen
und grün, und §7 trägt einen Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Integrationslauf und PostgreSQL 17 sind mit Go 1.27.5 ungefahren:** der
  Vorab-Lauf deckt PostgreSQL 18 ohne `make test-integration`. Träger ist der
  `e2e`-Lauf nach dem Push. — **Ausgang:** *entfallen* — `e2e`-Lauf
  51346295146 am Stand `1c6d85ec` ist mit PostgreSQL 17 und 18 grün.
- **Der Slice allein ist ungemessen:** der Vorab-Lauf trug die Go-Updates der
  fünf PRs mit. Träger sind die eigenen Läufe aus Liefer-Punkt 2. —
  **Ausgang:** *entfallen* — Implementer und Verifier haben den Slice-Stand
  selbst gemessen, ohne #12 und #14 (offen) und mit #16, #17 und #18, die vor
  der Diff-Basis auf `main` lagen; alle Läufe Exit 0 (§7, Verifikation §2).
- **Die `apk`-Revision kann erneut verschwinden:** mit dem Wechsel auf Alpine
  3.25 war `31.1-r1` nicht mehr beziehbar; ob das auch innerhalb eines
  Alpine-Zweigs geschieht, ist nicht gemessen. Dann bräche der Bau der Stufe
  `proto` auf kaltem Cache und mit ihm `make generated-sync`. Kein Sensor prüft
  die Revision vorab: `make pin-stale-all` liest nur Referenzen mit `@sha256:`.
  — **Ausgang:** *weiter offen* → Register
  [`BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar`](../observations/BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar/observation.md).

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

**Belege des Implementers** (gemessen am 2026-12-23 am Stand `2e90eca3`, je Lauf
der Exit-Code von `make` bzw. `docker` selbst; der Stand trägt die Go-Updates
der PRs #16, #17 und #18, nicht die von #12 und #14):

| Lauf | Exit | Gedruckte Zeile |
|---|---|---|
| `make image-stale` | 0 | `OK          golang:1.27-alpine == sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa` |
| `make pin-stale-race` | 0 | `OK          TOOLCHAIN_RACE_IMAGE (golang:1.27) == sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a` |
| `go version` in beiden Go-Images | 0 | `go version go1.27.5 linux/amd64` |
| `make generated-sync` | 0 | `generated-sync: OK — das committete Erzeugnis ist byte-gleich der Ausgabe des gepinnten Generators (Stufe proto-export)`; `git diff 66993a09 -- gen` ist leer |
| `make test` | 0 | 55 Zeilen `ok`, keine Zeile `FAIL` |
| `make test-store` | 0 | keine Zeile `FAIL` |
| `make test-replication` (PostgreSQL 18, nach `make test-store`) | 0 | `DB-Adapter-Coverage: 82.70% (gedeckt 956 von 1156 Statements; Profile gemergt: store,replication)` |
| `make test-notify` | 0 | `ok` für `natsnotify` und `natsstream` |
| `make image` | 0 | Image `sha256:e08afce2cbb2252c2d93cc1696881dec06627b5bbe78cc9f59be150219536720` |
| `docker build -f examples/Dockerfile -t pg-change-feed-go1275:examples .` | 0 | `naming to docker.io/library/pg-change-feed-go1275:examples 0.0s done` |
| `make gates` | 0 | `coverage-gate: OK — Coverage 84.20% erfüllt Schwelle 80%` |

**CVE-Scan des lokal gebauten Images** (`TRIVY_IMAGE` aus dem `Makefile`,
Trivy 0.75.0; das Image kommt als `docker save`-Archiv in den Container,
`$ARCHIV` ist sein Pfad außerhalb des Repos), Exit 0:

```text
docker save -o "$ARCHIV" ghcr.io/pt9912/pg-change-feed:dev
docker run --rm -v "$ARCHIV":/image.tar:ro aquasec/trivy@sha256:af6acf9a6b85dfe389a1941505c0ce9efef52a4719635e1a962f022a3d855daa image --input /image.tar --severity CRITICAL,HIGH --exit-code 1

│          Target           │   Type   │ Vulnerabilities │ Secrets │
│ /image.tar (debian 12.15) │  debian  │        0        │    -    │
│ pg-change-feed            │ gobinary │        0        │    -    │
```

Die Paketliste desselben Archivs (`--list-all-pkgs --format json`) nennt
`stdlib` `v1.27.5`: das Binary trägt die neue Toolchain, und der Scan liest sie.
**Gegenprobe:** `make image-cve` mit demselben `TRIVY_IMAGE` am selben Tag gegen
das veröffentlichte `:latest` endet rot und druckt
`Total: 13 (HIGH: 13, CRITICAL: 0)`, die `stdlib`-Funde mit `v1.27.1`. Die 0
gilt für das ganze Image; die vier Funde außerhalb der stdlib deckt der Stand der
PRs #16 (`klauspost/compress`) und #17 (`golang.org/x/net`), nicht dieser Slice.

**Lokal nicht gelaufen:** `make test-integration` und PostgreSQL 17; beides trägt
der Post-Push-Lauf `e2e`.

**Post-Push-Läufe am Stand `1c6d85ec`** (gemessen mit `gh run view`): `ci`
51346295089 grün; `e2e` 51346295146 grün (PostgreSQL 17 und 18); `examples`
51346295088 im ersten Versuch rot im Kotlin-Job (HTTP 429 von
`repo.maven.apache.org` beim Laden der Gradle-Plugins), im zweiten grün.

- **Was hat funktioniert:** Der Vorab-Lauf fand die Kopplung von Alpine-Wechsel
  und `protobuf-dev`-Revision vor dem Plan; beide gingen in einen Commit, und
  `make generated-sync` belegt das Erzeugnis als byte-gleich.
- **Was ging anders als geplant:** Der `e2e`-Lauf 51342273313 am Commit
  `66993a09`, vor der Hebung, war mit PostgreSQL 17 rot (Register, unten). Der
  Review-Befund F-1 (LOW) ist oben berichtigt; F-2 (INFO) ist hingenommen: die
  Aussage in `harness/sensors/generated-sync.md` gilt, der fehlende Lauf-Anker
  bestand vor dem Diff.
- **Steering-Loop-Eintrag:** benannte Lücke, nicht verkörpert: das Pin-Inventar
  ([`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md))
  umfasst alle Digest-Pins, aber keine exakt gepinnte Paketrevision. Wer ein
  Basis-Image hebt, prüft die darin installierten Revisionen von Hand
  (`apk policy <Paket>` im neuen Image); hier ist das eine, `protobuf-dev`.
- **Trigger-Audit:** Carveout — keiner aktiv. Coverage-Gate — Endstufe 80. Hard
  Rule — nichts fällig. ADR — **Vorlage an den Architect:** der
  Re-Evaluierungs-Trigger von
  [`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
  nennt „ein Pin …, den die Muster-Form nicht trifft und der real driftet“; das
  trifft auf `protobuf-dev` zu. Die andere Hälfte („P10 in vier
  aufeinanderfolgenden Nachtläufen rot …, ohne dass ein Hebe-Slice folgt“) ist
  zu bewerten: P10 war in den fünf Nachtläufen vom 2026-12-19 bis 2026-12-23 rot
  (je `4 OK, 13 DRIFT`), dieser Slice hebt zwei der Referenzen. Das Verdikt
  steht aus.
- **Beobachtungs-Register (`../observations/`):**
  - `BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar/`: Beleg
    `evidence/slice-go-1-27-5-digest-und-protobuf-dev.md` ergänzt — Zähler 3×,
    Schwelle erreicht; den Ausgang weist der Lese-Schritt der nächsten
    Welle-Closure zu.
  - `BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/`: Beleg
    `evidence/slice-go-1-27-5-digest-und-protobuf-dev.md` ergänzt, mit
    hergeleiteter Ursache — Zähler 2×, offen.
  - Unter dem Deckel, ohne Datei: Review F-1 (LOW, vor dem Merge gefunden,
    Träger-Typ Slice-Plan) in
    `BEO-PGC/nachzug-laesst-ueberholten-text-stehen` (27×).
- **Folge-Slices:** keiner.
- **Risiken aus §6:** drei Risiken, je ein Ausgang: zwei *entfallen*, eines
  *weiter offen* (Register); Belege in §6.
- **Drei Paarungen** (nach dem `git mv` `7f6a36e9` gemessen): Anker — kein Feld
  `liegt in`, kein Gegenstand. Folge-Slice — keiner genannt. Register — die drei
  genannten Verzeichnisse existieren mit 3, 2 und 27 Dateien unter `evidence/`.
  Kein Verweis auf den alten Pfad (`git grep 'in-progress/slice-go-1-27-5'`:
  kein Treffer am Stand `7f6a36e9`). Ergebnis: getragen.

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
führt; eine feinere Teilung für Pins gibt es dort nicht und der Slice braucht
keine.

**Vorgelagert — offene Beobachtungen sichten:** Register am Parent `9aeecbf6`
durchgegangen; Zähler ist die Zahl der Dateien unter `evidence/`:

- [`BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar`](../observations/BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar/observation.md)
  — 2×, offen. Die `protobuf-dev`-Revision ist ein Pin, den keine Achse P1 bis
  P10 liest. Die Closure zählt das als dieselbe Beobachtung (3×, §7); den
  Ausgang weist der Lese-Schritt der nächsten Welle-Closure zu. Dieser Slice
  baut keinen Sensor.
- [`BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit`](../observations/BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit/observation.md)
  — 2×, offen. Der advisory Lauf `image-scan` ist hier gelesen worden und führt
  zu diesem Slice; seit wann er rot ist, ist nicht gemessen.
- [`BEO-PGC/github-actions-unverifizierbar-lokal`](../observations/BEO-PGC/github-actions-unverifizierbar-lokal/observation.md)
  — 9×, verkörpert in [`AGENTS.md`](../../../../AGENTS.md) §3.10. Kein Workflow
  ändert sich; der Post-Push-Lauf wird trotzdem gelesen (§5).
- [`BEO-PGC/generierte-artefakte-ohne-sync-sensor`](../observations/BEO-PGC/generierte-artefakte-ohne-sync-sensor/observation.md)
  — 4×, verkörpert in `make generated-sync`, dem Beleg für die
  `protobuf-dev`-Hebung.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
