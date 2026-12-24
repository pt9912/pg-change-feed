# Verifikation slice-pin-digests-aktualisieren-2026-12

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-24 · **Stand:** `79365ca5`, Diff `64e24f50..79365ca5` (11 Commits), nicht gepusht.
**Gegenstand:** Slice-Plan `slice-pin-digests-aktualisieren-2026-12` gegen seine DoD, seine Entscheidungen und den Code.
**Eingang:** Belege des Implementers (Plan §7, Protokolle samt Exit-Dateien); Review [`review-slice-pin-digests-aktualisieren-2026-12.md`](review-slice-pin-digests-aktualisieren-2026-12.md) (F-1 MEDIUM, F-2 bis F-4 LOW, F-5 bis F-7 INFO).
**Bezug:** [`LH-QA-POR-001`](../../spec/lastenheft.md), [`LH-QA-POR-003`](../../spec/lastenheft.md), [`ADR-0164`](../plan/adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md), [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md), [`ADR-0129`](../plan/adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md).

## Verdikt: BESTANDEN

Die drei Liefer-Punkte sind erfüllt, F-1 bis F-4 und F-6 sind aufgelöst. Aus Sicht der Verifikation steht dem Push nichts entgegen, sofern `make gates` am Commit dieses Reports grün ist. Offen sind die Läufe nach dem Push und die Closure-Pflichten des Planners samt F-5.

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg |
|---|---|---|
| Liefer-Punkt 1: Hebung und Nachzug | erfüllt | Selbst gefahren: `make pin-stale-all` druckt für alle neun `OK`, Drift nur `d-migrate` und `a-check`; `make suchlauf-nachmessen` 34 von 34 Zeilen, 0 alte und 35 neue Digest-Zeilen. Der Diff außerhalb von `docs/` enthält nur Digests, Stand-Angaben und den `protobuf-dev`-Nachzug |
| Liefer-Punkt 2: Belege | erfüllt | Eigene Läufe an PostgreSQL 17.12, 18.7 und NATS 2.15.4 (2.); die übrigen Läufe an den Protokollen geprüft (3.) |
| Liefer-Punkt 3: Folgepflicht | erfüllt | (a) `Dockerfile` trägt `"protobuf-dev=~31.1"` in Anführungszeichen, `make generated-sync` Exit 0, `git status` leer. (b) `harness/sensors/generated-sync.md` §Sperren nennt `=~31.1`. (c) Der Absatz in `docs/maintainer/releasing.md` §3 steht vor dem Tag-Befehl im verlangten Wortlaut, Historie 1.16 vorhanden |
| `make gates` grün | erfüllt | Exit-Datei des Implementers am Stand der Fixrunde: 0. Der eigene Lauf am Commit dieses Reports steht in der Rückmeldung, weil er danach läuft |
| Review durchgeführt | erfüllt | Report in `b79b2b7f`, Fixrunde in `81e42bbb` und `79365ca5` |
| Läufe nach dem Push (`ci`, `e2e` 17 und 18, `examples`) | noch offen | erst nach dem Push möglich (`AGENTS.md` §3.10) |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | noch offen | Planner-Arbeit |

## 2. Eigene Läufe

Exit-Codes direkt gelesen, ohne Pipe. Die Replikations-Läufe liefen allein und nacheinander; der Rechner trug fremde Last (Load 18 bis 28 bei 20 Kernen).

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make pin-stale-all` | 2 (erwartet) | `17 Referenzen — 15 OK, 2 DRIFT, 0 UNBESTIMMT`; kein Abruflimit |
| `make image-stale` | 0 | zwei Zeilen `OK` |
| `make generated-sync` | 0 | vier Zeilen `geprueft: gen/…` |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `34 Zeilen stimmen` |
| `make doc-commits RANGE=64e24f50..79365ca5` | 0 | `0 Befund(e)` |
| `make doc-immutable RANGE=64e24f50..79365ca5` | 0 | `0 Befund(e)`; kein Form- und kein Umzugs-Commit in der Range |
| `make test-notify` | 0 | gestartet wurde `nats:2-alpine@sha256:fa092d22…` (aus `docker events`); das Image meldet `v2.15.4` |
| `make test-store` | 0 | gestartet wurde `postgres:18-alpine@sha256:8b91ad9f…`; `DB-Adapter-Coverage 82.70%` |
| `make test-replication PG_TEST_IMAGE=<Pin 17>` | 0 | `PostgreSQL 17.12: Keepalive inmitten der Transaktion …` |
| `make test-replication` | 0 | `PostgreSQL 18.7: Keepalive inmitten der Transaktion …` |

**Verworfener Anlauf.** Je ein früherer Lauf der beiden Replikations-Ziele endete mit Exit 2. Ich hatte sie versehentlich gleichzeitig gestartet; beide benutzen den Container-Namen `cdc-repl-test-pg`, und der zweite Lauf entfernte den Server des ersten (`conn closed`, `connection refused`, `no such host`). Das ist ein Bedienfehler des Verifiers und sagt nichts über die Pins; die Tabelle nennt die Wiederholung.

**Gegenprobe: fällt ein falscher Digest auf?** Alle Eingriffe auf Kopien im Scratchpad, ohne Änderung am Arbeitsbaum.

| Eingriff | Lauf | Exit | Ergebnis |
|---|---|---|---|
| eine der acht Kopien von PostgreSQL 18 (`tools/bench-lib.sh`) auf dem alten Digest | `make suchlauf-nachmessen` im Klon | 2 | 3 von 34 Zeilen weichen ab (alt 1 statt 0, neu 34 statt 35, PostgreSQL 18 7 statt 8) |
| NATS-Digest in einer Kopie von `compose.yaml` um ein Zeichen verändert | `tools/harness/pin-stale-all.sh` | 1 | `DRIFT compose.yaml:49 (nats:2-alpine)`, der unveränderte PostgreSQL-Pin daneben `OK` |
| nicht existierender NATS-Digest | `tools/harness/run-notify-tests.sh` | 125 | `failed to resolve reference`; der Test startet nicht |

## 3. Übernommene Läufe

Nicht wiederholt, an Protokoll und Exit-Datei geprüft; kein Zweifel, der eine Wiederholung verlangt.

- **`make test-integration`:** Exit 0, Messzeilen nennen PostgreSQL 18.7, Schlusszeile mit 21 Go-Zeilen und 59 Bash-Zeilen.
- **Stand der NATS-Läufe:** `compose.yaml` trägt den neuen Digest seit 06:17:27 (Änderungszeit der Datei). Die Integrationsläufe von Kotlin (Ende 06:31) und Python (Ende 06:34) und der zweite `make test-integration` (Ende 06:56, 1308 s) begannen danach, obwohl der NATS-Commit erst 06:56 entstand.
- **Test-Stufen der Bau-Ziele:** real ausgeführt, nicht aus dem Cache: C# 254 und 54, 25, 9, 61, 20; Python 252; Kotlin `:test` im SDK und in allen fünf Beispiel-Modulen.
- **`apk`-Zeile ohne Cache:** `Installing protobuf-dev (31.1-r4)`.
- **Rollout-Wache, Bench, Demo-Läufe, `make image-cve`:** Exit-Dateien 0; Trivy alt und neu je 0 Funde für Basis-Image und Binary.

## 4. Auflösung der Review-Befunde

| Befund | Stand | Prüfung |
|---|---|---|
| F-1 | aufgelöst | Kopf und Pin-Kommentar in `.github/workflows/e2e.yml` nennen beide 2026-12-24. Das Suchmuster ohne „real“ trifft am Parent 4 Zeilen, jetzt 0; das breite Datumsmuster trifft 6, davon 4 in ADRs ohne Bezug zu den neun Pins (selbst gelesen) |
| F-2 | aufgelöst | §7 nennt vier Zeilen; der eigene Lauf druckt vier |
| F-3 | aufgelöst | Der C#-Lauf wurde an NATS 2.15.4 nachgeholt, das Protokoll endet 07:04, also nach dem Pin-Commit. Eine Exit-Datei fehlt; die sechste Beleg-Zeile ist aber die letzte Anweisung des Skripts, das unter `set -euo pipefail` läuft. Exit 0 folgt damit aus dem Protokoll und stimmt mit der Angabe des Auftraggebers überein |
| F-4 | aufgelöst | §7 nennt beide direkten `docker build` mit Befehl, Grund und Ziel-Tag |
| F-5 | offen beim Planner | Plan §3 nennt den Aufruf ohne `ARGS` weiter |
| F-6 | aufgelöst | §7 nennt die Überschreitung der Auftragsgrenze. Die Protokolle belegen das 429 um 05:31 und 05:38 und den Erfolg um 06:07; die genaue Zahl der Abfragen ist übernommen, sie steht in keinem Protokoll vollständig |

## 5. Plan gegen Code und Entscheidungen

- **Dateien:** alle in Plan §3 genannten Dateien sind geändert, keine weitere außer Plan und Review-Report.
- **Abgrenzung §1:** eingehalten. `d-migrate` und `a-check` stehen auf dem alten Digest, ihre Folge-Slices liegen vor; kein Tag- oder Major-Wechsel; `spec/`, `docs/plan/adr/` und `docs/user/` sind nicht im Diff; die 33 Messangaben zu PostgreSQL stehen unverändert.
- **Commit-Schnitt:** je Pin-Gruppe ein Commit, die Folgepflicht getrennt, Messages mit den verlangten Kennungen.
- **[`ADR-0164`](../plan/adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md):** Entscheidung 1 und die drei Stellen der Folgepflicht sind umgesetzt; Entscheidung 2 steht als Anweisung in der Release-Anleitung, und `make image-stale` ist derzeit ohne Drift.
- **[`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md):** Alle neun Werte sind Index-Digests am unveränderten Tag, geprüft mit dem Maßstab von Festlegung 2 durch den eigenen Registry-Lauf.
- **[`ADR-0129`](../plan/adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md):** Der Trigger „Wechsel eines Pins“ ist bedient, der Keepalive-Test ist an 17.12 und 18.7 grün.
- **[`LH-QA-POR-001`](../../spec/lastenheft.md), [`LH-QA-POR-003`](../../spec/lastenheft.md):** kein Test und keine Schwelle geändert; beide PostgreSQL-Linien und die Compose-Umgebung laufen an den neuen Pins, Compose an 17.12 erst nach dem Push.

Kein eigener neuer Befund.

## 6. Offen

- `ci`, `e2e` mit PostgreSQL 17 und 18 sowie `examples` am gepushten Stand; das trägt zugleich §6 Risiko 1 und 2.
- F-5 (Aufruf ohne `ARGS` in Plan §3), Lerneintrag, Register und Risiko-Ausgänge bei der Closure.
