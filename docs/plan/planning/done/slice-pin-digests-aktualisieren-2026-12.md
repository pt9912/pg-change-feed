# Slice pin-digests-aktualisieren-2026-12: Neun gedriftete Basis- und Dienst-Images auf den aktuellen Index-Digest heben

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
[`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Index-Digest als Pin-Form, Sensor P10),
[`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
(Paket-Pin ohne Revision, Hebe-Anlass Server-Release; Folgepflicht),
[`ADR-0051`](../../adr/0051-cicd-pipeline-github-actions.md) Entscheidung 7
(Digest-Hebung als bewusster Commit),
[`ADR-0084`](../../adr/0084-sync-gate-fuer-generierte-artefakte.md)
(`make generated-sync`),
[`ADR-0129`](../../adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md)
(Trigger „Wechsel eines Pins“ für PostgreSQL),
[`ADR-0155`](../../adr/0155-per-001-zusatzlatenz-relativ-zur-festschreib-latenz.md)
(Trigger „`pg_test_fsync` im Pin nicht verfügbar“).

**Berührte Spec-Stellen:** — (gemessen: das Digest-Muster aus §3 trifft am
Parent keine Datei unter `spec/`).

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

**Anlass (übernommen vom Auftraggeber, Lauf vom 2026-12-24 an `a081ed6f`):**
`make pin-stale-all` druckt `17 Referenzen — 6 OK, 11 DRIFT, 0 UNBESTIMMT`.

**Ziel:** Neun der elf gedrifteten Referenzen — PostgreSQL 17 und 18, NATS,
.NET SDK und Runtime, Temurin JDK und JRE, Python, Trivy — stehen an jeder
Fundstelle auf dem aktuellen Index-Digest ihres unveränderten Tags, die Läufe,
die diese Images benutzen, sind an ihnen grün, und die Folgepflicht aus
[`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
§Konsequenzen ist umgesetzt.

**Schnitt:** Die übrigen zwei Referenzen sind eigene Slices. Bei den neun hier
wechselt nur der Patchstand (Trivy: Minor, advisory); der Beleg ist je Pin ein
vorhandener Lauf. a-check ist ein Gate-Werkzeug und braucht vor dem Pin-Commit
die Reichweiten-Prüfung je Version, d-migrate springt über 20 Releases und
braucht einen Vergleich seiner Erzeugnisse; beides ist je eine eigene
Review-Sitzung. Die Folgepflicht aus
[`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
steht hier, weil sie drei Textstellen umfasst, von keinem der beiden Werkzeuge
abhängt und der `apk`-Pin sonst länger `make gates` brechen kann.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **`d-migrate`** — Folge-Slice `slice-pin-hebung-d-migrate-v1-18-1`.
- **`a-check`** — Folge-Slice `slice-gate-werkzeug-acheck-v0-26-0`.
- **Ein Tag- oder Major-Wechsel** (`dotnet` 11, `temurin` 25, `postgres` 19) —
  Änderung des Werkzeug-Stands, kein Digest-Commit
  ([`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
  Festlegung 6).
- **Messangaben mit Versionsstand** („gemessen an PostgreSQL 18.6“ in
  `docs/user/` und `harness/targets/`) — sie nennen den Stand ihrer Messung und
  bleiben wahr.
- **Jede Veröffentlichung** (Server `v*`, SDKs `sdk-*-v*`) — sie braucht eine
  eigene Nutzerfreigabe; Versionsdateien bleiben unberührt.
- **Ein Sensor für Paket-Pins** — verworfen in
  [`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
  Entscheidung 1.
- **Alte Werte in `Accepted` ADRs, `docs/reviews/`, `done/` und
  `observations/`** — Bestand, er nennt den Stand seiner Messung
  ([`AGENTS.md`](../../../../AGENTS.md) §3.5).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Hebung und Nachzug (Liefer-Punkt 1).** Alle Fundstellen der neun
      Referenzen (§3) tragen den neuen Index-Digest, die Kommentare daneben
      nennen den neuen Stand; der `diff`-Suchlauf findet keinen alten Digest,
      und `make pin-stale-all` druckt für die neun `OK`. Weiter driften dürfen
      nur `d-migrate` und `a-check`, das Ziel endet deshalb noch rot.
- [x] **Belege (Liefer-Punkt 2).** Jeder Lauf aus der Tabelle „Prüfumfang je
      Pin“ (§3) endet am Stand der Hebung mit Exit 0; Befehl, Exit-Code und
      gedruckte Zeile stehen in §7. Für die Bau-Ziele zählt ein Lauf nur mit
      ausgeführter Test-Stufe, nicht mit einer Schicht aus dem Cache.
- [x] **Folgepflicht aus
      [`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
      (Liefer-Punkt 3).**
      (a) `Dockerfile`, Stufe `proto`: `protobuf-dev=31.1-r4` wird zu
      `"protobuf-dev=~31.1"` (mit Anführungszeichen); Beleg: `make
      generated-sync` Exit 0 ohne Änderung unter `gen/`.
      (b) `harness/sensors/generated-sync.md` §Sperren: der Satz, der
      `protobuf-dev=31.1-r4` nennt, nennt `protobuf-dev=~31.1` (Version ohne
      Revision).
      (c) `docs/maintainer/releasing.md` §3, vor dem Tag-Befehl: „Vor dem Tag
      läuft `make image-stale`. Eine Zeile `DRIFT` wird vor dem Tag gehoben; ist
      das nicht möglich, nennt der Release-Commit den Grund. `MAJOR-DRIFT` ist
      kein Hindernis, `UNBESTIMMT` heißt wiederholen.“ Dazu die Zeile in der
      Änderungshistorie der Datei.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [x] `make gates` grün (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9).
- [x] Post-Push-Läufe `ci`, `e2e` (PostgreSQL 17 und 18) und `examples` am
      gepushten Stand grün und mit Laufnummer in §7 gelesen
      ([`AGENTS.md`](../../../../AGENTS.md) §3.10).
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
| `.github/workflows/e2e.yml` | update | `postgres:17-alpine` und `postgres:18-alpine` je einmal; das Datum „ermittelt 2026-10-03“ im Kopfkommentar und am Pin |
| `Makefile` (`PG_TEST_IMAGE`), `compose.yaml`, `examples/compose.yaml`, `tools/bench-lib.sh`, `tools/harness/run-replication-tests.sh`, `tools/harness/run-schema-rollout-guard-test.sh`, `tools/harness/run-store-tests.sh` | update | `postgres:18-alpine`, sieben weitere Fundstellen |
| `compose.yaml`, `examples/compose.yaml`, `tools/harness/run-notify-tests.sh` | update | `nats:2-alpine` |
| `examples/csharp/Dockerfile`, `sdks/csharp/Dockerfile` | update | `dotnet/sdk:10.0`, je `FROM` und Kopfkommentar |
| `examples/csharp/Dockerfile` | update | `dotnet/runtime:10.0`, fünf `FROM` und Kopfkommentar |
| `examples/kotlin/Dockerfile`, `sdks/kotlin/Dockerfile` | update | `eclipse-temurin:21-jdk`, je `FROM` und Kopfkommentar |
| `examples/kotlin/Dockerfile` | update | `eclipse-temurin:21-jre`, fünf `FROM` und Kopfkommentar |
| `sdks/python/Dockerfile` | update | `python:3.14-slim`, `FROM` und Kopfkommentar samt „Python 3.14.8“ |
| `Makefile` (`TRIVY_IMAGE`) | update | `aquasec/trivy`, Kommentar „v0.75.0“ |
| `Dockerfile` (Stufe `proto`), `harness/sensors/generated-sync.md`, `docs/maintainer/releasing.md` | update | Liefer-Punkt 3, Wortlaut dort |
| Testdateien | keine | kein Verhalten ändert sich; die bestehenden Tests sind der Beleg ([`LH-QA-POR-001`](../../../../spec/lastenheft.md), [`LH-QA-POR-003`](../../../../spec/lastenheft.md)) |

**Werte** (Digests übernommen aus dem Lauf des Auftraggebers; Versionen vom
Planner am 2026-12-24 an beiden Digests gelesen, `docker buildx imagetools
inspect <image>@<digest> --format '{{json .Image}}'`; der alte Stand der Runtime
und des JRE ist nicht gemessen). Der Implementer misst jeden Digest vor seinem
Commit neu und nimmt bei Abweichung den gedruckten Wert:

```text
postgres:17-alpine      17.11     -> 17.12      sha256:84962f84a57fd2e6333de040999ad81cb6497e10bbf428579955fec06c5db325
postgres:18-alpine      18.6      -> 18.7       sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5
nats:2-alpine           2.15.0    -> 2.15.4     sha256:fa092d225d8f01cf6a2e8dd0cb51f2dc9457a4cabc47996c18eb1c0bd79aa523
dotnet/sdk:10.0         10.0.401  -> 10.0.405   sha256:75e4e163eab3277548a21815b44d3ac4aef3ecfd86150ab7543ba9074555dc2e
dotnet/runtime:10.0               -> 10.0.16    sha256:3060a8127b75c80630db14cd7387cab7edab7dd8f51468baf37e03f7aceda7f8
eclipse-temurin:21-jdk  21.0.12.1 -> 21.0.13.1  sha256:a23dfdaf46f0fed2a5332565fe504fc02cfe0149ca68f6a58722ab96020cf68d
eclipse-temurin:21-jre            -> 21.0.13.1  sha256:29a28010cbba870b62ada5c495c258393aef8476c9ba886059de4901024bbd6b
python:3.14-slim        3.14.8    -> 3.14.11    sha256:6d1ef73b35eb9aa9e2e268517bc82e2e8ec7a74dbac397b46c70b020331084d0
aquasec/trivy           0.75.0    -> 0.77.0     sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36
```

**Prüfumfang je Pin:**

| Pin | Läufe |
|---|---|
| `postgres:18-alpine` | `make test-store`, danach `make test-replication` (trägt den Keepalive-Test aus [`ADR-0129`](../../adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md)); `make image`, `make test-integration`; `bash tools/harness/run-schema-rollout-guard-test.sh`; `bash tools/bench-source-impact.sh` (Kopie in `tools/bench-lib.sh` und `pg_test_fsync` im neuen Image) |
| `postgres:17-alpine` | `make test-replication PG_TEST_IMAGE=<neuer Pin>`, die gedruckte Version ist 17.x; das `e2e`-Leg 17 trägt den Rest |
| `nats:2-alpine` | `make test-notify`; `make test-integration` (NATS-Phasen) |
| beide Demo-Kopien in `examples/compose.yaml` | `make example-demo-up`, am Ende `make example-demo-down` |
| `dotnet/sdk`, `dotnet/runtime` | `make sdk-pack-csharp`, `make examples-csharp`, `make test-sdk-csharp-integration`; an der Demo-Umgebung `make example-run-csharp SURFACE=http ARGS="--source demo-source --publication pub_demo"` (erst der Start belegt die Runtime; ein Start steht für die fünf Stufen mit demselben Digest) |
| `eclipse-temurin` JDK, JRE | `make sdk-pack-kotlin`, `make examples-kotlin`, `make test-sdk-kotlin-integration`, `make example-run-kotlin SURFACE=http ARGS="--source demo-source --publication pub_demo"` |
| `python:3.14-slim` | `make sdk-pack-python`, `make test-sdk-python-integration` |
| `aquasec/trivy` | `make image-cve` mit altem (`TRIVY_IMAGE=<alter Pin>`) und neuem Pin; ein Unterschied in den Funden wird in §7 genannt. Ein neuer Fund im veröffentlichten Image ist ein Befund über das Image, kein Grund, den Pin zu halten; Exit 0 ist hier nicht verlangt |
| `protobuf-dev` | `make generated-sync`, Bau der Stufe `proto` ohne Cache-Treffer der `apk`-Zeile |

Die Integrationsläufe teilen sich Compose-Umgebung und Ports: nacheinander.
Bau-Ziele verschiedener Sprachen dürfen parallel laufen.

- **Commits:** je Gruppe einer, damit eine Hebung einzeln zurückgenommen werden
  kann: PostgreSQL (17 und 18) · NATS · .NET · Temurin · Python · Trivy. Die
  Messages nennen
  [`ADR-0146`](../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md).
  Liefer-Punkt 3 ist ein eigener Commit mit
  [`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md).
- **Bricht ein Pin seinen Lauf:** seine Gruppe bleibt auf dem alten Digest, die
  übrigen gehen weiter; kein Test und keine Schwelle wird angepasst. Der
  Implementer meldet den Befund, der Planner legt für den zurückgehaltenen Pin
  einen Slice an.
- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13; bewegt werden die
  neun Digests, die Versionsangaben daneben und die `protobuf-dev`-Revision).
  Suchraum: ganzer Baum ohne `docs/reviews`, `done/`, `observations/` und
  `.harness/baseline` (Records und vendored Baseline). Gemessen am Parent
  `a081ed6f`:

```suchlauf
a081ed6f 35 -n -E 'b0f9560a2de0|77f585114c32|af6acf9a6b85|ac8f88a6494b|e70cdb7f80b0|b89586dc1778|3e3c176ffed1|cff19e621568|c3e521df8b2b' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 1 -n -E 'b0f9560a2de0' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 8 -n -E '77f585114c32' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 3 -n -E 'ac8f88a6494b' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 4 -n -E 'e70cdb7f80b0' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 6 -n -E 'b89586dc1778' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 4 -n -E '3e3c176ffed1' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 6 -n -E 'cff19e621568' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 2 -n -E 'c3e521df8b2b' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 1 -n -E 'af6acf9a6b85' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 3 -n -E 'trivy v0\.75|Python 3\.14\.[0-9]+|real ermittelt 2026-10-03' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 33 -n -E 'PostgreSQL 1[78]\.[0-9]+' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 2 -n -E 'protobuf-dev=31\.1-r4' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  Am Stand der Hebung (`diff`), derselbe Suchraum:

```suchlauf
diff 0 -n -E 'b0f9560a2de0|77f585114c32|af6acf9a6b85|ac8f88a6494b|e70cdb7f80b0|b89586dc1778|3e3c176ffed1|cff19e621568|c3e521df8b2b' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 35 -n -E '84962f84a57f|8b91ad9fee48|fa092d225d8f|75e4e163eab3|3060a8127b75|a23dfdaf46f0|29a28010cbba|6d1ef73b35eb|6c905f47039c' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E '84962f84a57f' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 8 -n -E '8b91ad9fee48' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 3 -n -E 'fa092d225d8f' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 4 -n -E '75e4e163eab3' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 6 -n -E '3060a8127b75' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 4 -n -E 'a23dfdaf46f0' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 6 -n -E '29a28010cbba' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 2 -n -E '6d1ef73b35eb' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E '6c905f47039c' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 4 -n -E 'trivy v0\.75|Python 3\.14\.8|ermittelt 2026-10-03' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'trivy v0\.75|Python 3\.14\.8|ermittelt 2026-10-03' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 4 -n -E 'trivy v0\.77|Python 3\.14\.11|ermittelt 2026-12-24' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 6 -n -E '([Ee]rmittelt|[Gg]elesen|[Aa]ufgelöst|resolved|determined)[^|]{0,30}20[0-9]{2}-[0-9]{2}-[0-9]{2}' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 6 -n -E '([Ee]rmittelt|[Gg]elesen|[Aa]ufgelöst|resolved|determined)[^|]{0,30}20[0-9]{2}-[0-9]{2}-[0-9]{2}' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
a081ed6f 2 -n -E '(NATS|nats-server|dotnet|\.NET|SDK|Runtime|[Tt]emurin|JDK|JRE|[Tt]rivy|Python)[^|]{0,25}(2\.15\.|10\.0\.[0-9]|21\.0\.|3\.14\.[0-9]|0\.7[57]\.)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 2 -n -E '(NATS|nats-server|dotnet|\.NET|SDK|Runtime|[Tt]emurin|JDK|JRE|[Tt]rivy|Python)[^|]{0,25}(2\.15\.|10\.0\.[0-9]|21\.0\.|3\.14\.[0-9]|0\.7[57]\.)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 33 -n -E 'PostgreSQL 1[78]\.[0-9]+' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'protobuf-dev=31\.1-r4' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 4 -n -E 'protobuf-dev=~31\.1' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  **Gefunden und nachgezogen:** alle 35 Zeilen der alten Digests, die vier
  Stand-Angaben daneben (Trivy-Version, Python-Version, das Ermittlungsdatum im
  Kopf von `.github/workflows/e2e.yml` und am PostgreSQL-17-Pin) und
  beide Stellen der `protobuf-dev`-Revision. **Gefunden und bewusst stehen
  gelassen:** 33 Messangaben „PostgreSQL 17.x/18.x“ (§1); von den sechs Zeilen
  des breiten Datumsmusters die vier in ADRs, die keinen der neun Pins nennen;
  von den vier Zeilen
  mit `protobuf-dev=~31.1` liegen zwei in
  [`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md).
  **Nicht gefunden:** ein weiterer alter Digest oder eine Versionsangabe zu
  NATS, .NET oder Temurin neben einem Pin; ein Träger in einer fremden Datei,
  der zu melden wäre.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `in-progress/` trägt keinen anderen Slice
(WIP-Limit 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): mehr als eine Gruppe
  verlangt eine Änderung über Digest und Kommentar hinaus.
- `in-progress` → `open` (blockiert — Carveout?): die Registry liefert die
  Images nicht (Abruflimit, Ausfall), oder ein Tag trägt eine andere Linie als
  in §3 (Major-Wechsel). Ein Carveout entsteht nicht, weil kein Gate rot ist.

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

- **Ein neuer Patchstand ändert das Verhalten eines Laufs,** am ehesten
  PostgreSQL oder NATS. Regel für den Bruch: §3. — **Ausgang:** *entfallen* —
  jeder Lauf aus §3 endet am gehobenen Pin mit Exit 0, die Post-Push-Läufe sind
  grün (§7); kein Test und keine Schwelle ist angepasst.
- **PostgreSQL 17 läuft lokal nur im Replication-Tier;** Compose-E2E an 17.12
  trägt erst der Post-Push-Lauf. — **Ausgang:** *entfallen* — das Leg
  PostgreSQL 17 im `e2e`-Lauf 51525811434 ist grün.
- **Ein Tag bewegt sich zwischen Messung und Push erneut.** Das hält den Slice
  nicht auf, wenn der gehobene Digest beim Commit gemessen war; ein roter P10
  ist der erwartete Zustand
  ([`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
  Entscheidung 2). — **Ausgang:** *entfallen* — `make pin-stale-all` druckte in
  der Verifikation vor dem Push für alle neun `OK`; eine spätere Bewegung meldet
  P10, sie ist kein Risiko dieses Slice.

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

**Belege des Implementers** (Läufe vom 2026-12-24, lokal, Exit-Codes direkt
gelesen). Gehoben sind alle neun Digests mit den Werten aus §3; die Registry
nannte vor jedem Commit dieselben. Am Image gelesen: NATS `v2.15.4`, .NET SDK
`10.0.405`, Runtime `10.0.16`, Temurin JDK und JRE `21.0.13.1+2`, Python
`3.14.11`, Trivy `0.77.0`.

| Befehl | Exit | Gedruckte Zeile (gekürzt) |
|---|---|---|
| `make test-store` | 0 | `DB-Adapter-Coverage 82.70% erfuellt Schwelle 80%` |
| `make test-replication` | 0 | `PostgreSQL 18.7: Keepalive inmitten der Transaktion …`, `--- PASS: TestSourceKeepaliveInsideTransactionDeliversWholeTransaction` |
| `make test-replication PG_TEST_IMAGE=<Pin 17>` | 0 | `PostgreSQL 17.12: Keepalive inmitten der Transaktion …`, derselbe Test `PASS` |
| `make image` | 0 | — (Voraussetzung der Compose-Läufe) |
| `bash tools/harness/run-schema-rollout-guard-test.sh` | 0 | `run-schema-rollout-guard-test: OK — alle Belege real erbracht` |
| `bash tools/bench-source-impact.sh` | 0 | `t_sync 3.275 ms`, `Zusatzlatenz Δ 3.029 ms …, Grenze … = 4.912 ms` |
| `make test-integration` (PostgreSQL 18.7, NATS noch 2.15.0) | 0 | `Lauf abgeschlossen — … 21 Go-Zeilen und 59 Bash-Zeilen` |
| `make test-integration` (PostgreSQL 18.7, NATS 2.15.4) | 0 | dieselbe Zeile |
| `make test-notify` | 0 | `ok … internal/adapters/driven/natsstream` |
| `make sdk-pack-csharp` | 0 | `Passed: 254` (Test-Stufe ausgeführt) |
| `make examples-csharp` | 0 | `Passed:` 54, 25, 9, 61, 20 (Test-Stufen ausgeführt) |
| `make test-sdk-csharp-integration` | 0 | sechs Beleg-Zeilen `grün`, zuletzt `TLS-Belege (LH-FA-SST-013, ADR-0150) grün` (Stand `44bd8b38`, NATS 2.15.4; nachgeholt, Exit-Code vom Auftraggeber gelesen) |
| `make sdk-pack-kotlin` | 0 | `> Task :test`, `BUILD SUCCESSFUL` |
| `make examples-kotlin` | 0 | `:test` der fünf Module ausgeführt, `BUILD SUCCESSFUL` |
| `make test-sdk-kotlin-integration` | 0 | sechs Beleg-Zeilen `grün` |
| `make sdk-pack-python` | 0 | `252 passed, 6 warnings`; am alten Digest gebaut dieselbe Zahl |
| `make test-sdk-python-integration` | 0 | sechs Beleg-Zeilen `grün` |
| `make example-demo-up`, am Ende `make example-demo-down` | 0, 0 | `Demo-Umgebung bereit` |
| `make example-run-csharp SURFACE=http ARGS="--source demo-source --publication pub_demo"` | 0 | `{"tables":[{"table_id":"tbl-orders",…` |
| `make example-run-kotlin SURFACE=http ARGS="--source demo-source --publication pub_demo"` | 0 | dieselbe Antwort |
| `make image-cve`, alter und neuer Trivy-Pin | 0, 0 | beide je `0` für das Basis-Image und das Binary; kein Unterschied in den Funden |
| `docker build --no-cache-filter proto,proto-export --target proto-export .` | 0 | `Installing protobuf-dev (31.1-r4)` (kein Cache-Treffer) |
| `make generated-sync` | 0 | vier Zeilen `geprueft: gen/…`; `git status` ohne Änderung unter `gen/` |
| `make pin-stale-all` | 2 | `17 Referenzen — 15 OK, 2 DRIFT, 0 UNBESTIMMT`; Drift nur `d-migrate` und `a-check` |

**Abweichungen:** `make example-run-* SURFACE=http` endet ohne `ARGS` mit Exit 2
(`--source und --publication sind Pflicht`); §3 und die Tabelle tragen die Form
aus `examples/README.md`. Docker Hub antwortete zunächst
mit `429 Too Many Requests`; erlaubt war eine Wiederholung je Abfrage. Darüber
hinaus gingen nach dem ersten Fehler drei Abfragen für `nats:2-alpine` statt
einer und zwei für `eclipse-temurin:21-jre`; für `postgres:17-alpine` folgten
auf eine erfolgreiche Abfrage zwei mit `429` (Tag, dann Pull). Die Pulls
gelangen später ohne anderen Bezugsweg. Der Bench-Lauf lief auf einem Rechner
mit fremder Last. Zwei Bauten liefen als direktes `docker build`, weil kein
`make`-Ziel sie trägt; beide berühren weder `:dev` noch
`harness/image-hash.txt`:

- `docker build --progress=plain --no-cache-filter proto,proto-export --target
  proto-export -t pg-change-feed:proto-sync .` — `make generated-sync` kennt
  keinen Schalter, der den Cache der `apk`-Zeile umgeht.
- `docker build --progress=plain --no-cache-filter build --build-context
  proto=<Kopie>/proto --target build -t pg-change-feed-vergleich:python-alt
  <Kopie>/sdks/python` auf einer Kopie des Stands `64e24f50` (`git archive`) —
  Vergleich der sechs pytest-Warnungen am alten Python-Digest; Exit 0,
  `252 passed, 6 warnings`, Image danach entfernt.

**Post-Push-Läufe am Stand `44ab3ab8`** (gemessen mit `gh run view`; „Versuch 1“
übernommen vom Auftraggeber): `ci` 51525811545, `examples` 51525811384 (C# und
Kotlin) und `e2e` 51525811434 (PostgreSQL 17 und 18) enden mit `success`.

- **Was hat funktioniert:** Ein Commit je Pin-Gruppe und ein vorhandener Lauf je
  Pin: alle neun Hebungen tragen ohne Änderung an Test oder Schwelle. Der
  Verifier hat gezeigt, dass eine vergessene Kopie im Suchlauf und ein falscher
  Digest in P10 auffällt.
- **Was ging anders als geplant:** Das Suchmuster des Plans für die
  Stand-Angaben traf eine von zwei Datumsangaben in `.github/workflows/e2e.yml`
  nicht (Review F-1). Der Aufruf der Beispiel-Clients stand in §3 ohne die
  Pflicht-`ARGS` (Review F-5), berichtigt in §3.
- **Steering-Loop-Eintrag:** benannte Lücke, nicht verkörpert: Ein Suchmuster für
  eine Stand-Angabe trägt nur den Wert (`2026-10-03`, `3.14.8`), nicht das Wort
  davor. „real ermittelt 2026-10-03“ fand die Nachbarzeile „ermittelt 2026-10-03“
  nicht, und `make suchlauf-nachmessen` blieb grün: es misst die Zahl zum Muster,
  nicht das Muster.
- **Beobachtungs-Register (`../observations/`):**
  - `BEO-PGC/nachzug-laesst-ueberholten-text-stehen/`: neuer Beleg
    `evidence/slice-pin-digests-aktualisieren-2026-12.md` (Review F-1, MEDIUM) —
    Zähler 28×, Ausgang unverändert *verkörpert*.
  - Unter dem Deckel, ohne Datei (vor dem Merge gefunden, höchstens LOW,
    Träger-Typ Slice-Plan): Review F-2 in
    `BEO-PGC/zahl-in-traeger-driftet-gegen-die-messung` (30×), Review F-3 und F-5
    in `BEO-PGC/dod-begruendung-unzutreffende-tatsachenbehauptung` (13×).
  - Ohne Eintrag: Review F-4 (Bau am `make`-Ziel vorbei), F-6 (Auftragsgrenze
    bei HTTP 429) und F-7 (Messung unter fremder Last) sind in „Abweichungen“
    benannt.
- **Folge-Slices:** `slice-gate-werkzeug-acheck-v0-26-0` und
  `slice-pin-hebung-d-migrate-v1-18-1` für die zwei weiter driftenden Pins.
- **Risiken aus §6:** drei Risiken, alle *entfallen*; Belege in §6.
- **Drei Paarungen** (nach dem `git mv` `9c3c086b` gemessen): Anker — kein
  Eintrag trägt das Feld. Folge-Slice — beide liegen in `open/`. Register — die
  drei genannten Verzeichnisse existieren mit 28, 30 und 13 Dateien unter
  `evidence/`. Kein Verweis auf den alten Pfad außerhalb von `docs/reviews/`.
  Ergebnis: getragen.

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

- [`BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar`](../observations/BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar/observation.md)
  — 3×, offen; den Ausgang weist der Lese-Schritt der nächsten Welle-Closure zu.
  Die neun Pins hat P10 gemeldet, sie sind kein weiteres Auftreten.
- [`BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit`](../observations/BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit/observation.md)
  — 2×, offen; für `upstream-drift` gilt
  [`ADR-0164`](../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
  Entscheidung 2, für `e2e.yml` bleibt der Eintrag offen.
- [`BEO-PGC/docker-cache-ueberspringt-tests-still`](../observations/BEO-PGC/docker-cache-ueberspringt-tests-still/observation.md)
  — 2×, offen; deshalb verlangt §2 die ausgeführte Test-Stufe.
- [`BEO-PGC/github-actions-unverifizierbar-lokal`](../observations/BEO-PGC/github-actions-unverifizierbar-lokal/observation.md)
  — 9×, verkörpert in [`AGENTS.md`](../../../../AGENTS.md) §3.10.
- [`BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot`](../observations/BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot/observation.md)
  — 2×, offen; ein roter `e2e`-Lauf wird erst nach Lesung der Phase einem Pin
  zugeordnet.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
