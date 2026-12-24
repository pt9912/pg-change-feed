# ADR-0166: Driving Adapter importieren keine Outbound Ports; Ausnahme ist die Schema-Persistenz des Replication Stream

**Status:** Accepted — Supersedes [`ADR-0042`](0042-transport-typen-am-port.md)
(nur der letzte Teil der Fitness-Zeile, „`adapters/driving` bleibt auf
`port/inbound` und `domain` beschränkt“) · Supersedes
[`ADR-0041`](0041-a-check-maschinenform-architekturpruefung.md) (nur die Regel
„Driving nur über Inbound-Ports“ in §Entscheidung, soweit sie die Ausnahmen aus
Entscheidung 1 und 2 nicht nennt). Alles Übrige bleibt in Kraft.

**Datum:** 2026-12-24

**Autor:** pt9912 (Architect-Rolle, Modul 8)

**Bezug:** [`ADR-0041`](0041-a-check-maschinenform-architekturpruefung.md) ·
[`ADR-0042`](0042-transport-typen-am-port.md) ·
[`ADR-0165`](0165-wanduhr-verbot-maschinell-ueber-a-check.md) (Wanduhr-Verbot in
derselben Datei) · [`ADR-0015`](0015-schema-evolution.md) (`SchemaStorePort`) ·
[`ADR-0024`](0024-observability-ausserhalb-der-domain.md) (Logging hinter einem
Port) · [`ADR-0116`](0116-backfill-schema-version-referenz-reichweite.md)
(Schreiber der Schema-Versionen) ·
[`LH-FA-SCH-005`](../../../spec/lastenheft.md)

**Schärft:** [`ARC-005`](../../../spec/architecture.md) und
[`architecture.md §2`](../../../spec/architecture.md) (was die Schicht Driving
importieren darf)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md`
§Ziel-Form: ADR (MADR).

---

## Kontext

`ADR-0042` beschränkt die Driving Adapter auf `port/inbound` und `domain` und
nennt `make a-check` als Prüfer. Beides trifft nicht zu (gemessen an `74b64b20`):

- 13 der 19 Nicht-Test-Dateien unter `internal/adapters/driving` importieren
  `port/outbound`. Zwölf davon benutzen `LogPort` oder `NoopLog`, zwei den
  `SchemaStorePort`; `replication/receive/receive.go` zählt zu beiden Gruppen.
  Dazu kommen Importe von `port/apiauth` und `port/apifault`, zwei Paketen für
  die Driving Adapter.
- a-check meldet nichts davon, weil `.a-check.yml` Inbound und Outbound Ports in
  einer Schicht führt.

Logging ändert kein Ergebnis. `SchemaStorePort` ist dagegen ein echter Weg an den
Use Cases vorbei: `Assembler.observeRelation` in
`replication/mapper/mapper.go` liest die Schema-Version, bewertet die Änderung
und registriert eine neue. Eine zweite Umsetzung derselben Logik gibt es nicht,
und ein Fehlverhalten ist nicht gefunden. Changes und Quell-Bestätigung laufen
über Inbound Ports.

Plan, Review und Verifikation der Änderung, die den Zugriff einführte, nennen die
Regel nicht. Lesen allein hat hier nicht gereicht.

## Entscheidung

1. **Ein Driving Adapter importiert keine Outbound Ports.** Aus dem eigenen Repo
   erlaubt sind Inbound Ports, Domain-Typen, die erzeugte Vertragsfläche unter
   `gen/**` und die gemeinsamen Pakete `apiauth`, `apifault` und `logport`.
2. **Eine Ausnahme: der Replication Stream** (`internal/adapters/driving/replication/**`)
   darf `SchemaStorePort` samt seinen Fehlerwerten benutzen. Die
   Re-Versionierung bleibt im Mapper.
3. **Logging ist kein Outbound Port der Driving Adapter.** `LogPort` und
   `NoopLog` stehen in `internal/application/port/logport`; `port/outbound` führt
   beide Namen als Alias, damit Driven Adapter, Use Cases und Bootstrap
   unverändert bleiben.
4. **a-check prüft Entscheidung 1.** `.a-check.yml` trennt die Schichten
   `ports` und `outbound` sowie `driving`, `stream` und `driven`. Eine Kante
   `driving` → `outbound` gibt es nicht. Das Wanduhr-Verbot aus `ADR-0165` bekommt
   eine eigene Zeile für `outbound`, sonst gälte es dort nicht mehr.
5. **Vier Testdateien stehen in `composition_root`:**
   `grpc/administration_test.go`, `http/diagnose_test.go`,
   `http/errorcode_test.go` und `http/readchanges_test.go`. Sie geben Fehlerwerte
   der Outbound Ports in ihre Fakes. Sie sind einzeln genannt, damit ein weiterer
   Test mit einem solchen Import auffällt.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nur den Wortlaut an den Bestand anpassen | kein Code | die Regel bleibt eine Lese-Handlung, die beim `SchemaStorePort` nicht gegriffen hat |
| **B — Wortlaut, Log-Paket und getrennte Schichten (gewählt)** | ein HTTP- oder gRPC-Endpunkt mit Outbound-Zugriff macht `make gates` rot; kein Verhalten ändert sich | die Ausnahme gilt in a-check für das ganze Paket (§Konsequenzen) |
| C — wie B, dazu die Re-Versionierung hinter einem Inbound Port mit Use Case | keine Ausnahme mehr | Umbau im Erfassungspfad ohne Fehlverhalten als Anlass; Fehlerklasse, Bindungsstand und Nebenläufigkeit müssten gleich bleiben |
| D — wie B, mit `role: adapter` an den drei Adapter-Schichten | Befunde heißen weiter `lateral-adapter` | 12 Falschbefunde im Bestand (gemessen): a-check hält dann `decode`, `mapper` und `receive` für getrennte Adapter |

## Konsequenzen

- Positiv: Die Regel stimmt mit dem Bestand überein, und ein neuer Driving Adapter
  fällt ohne Konfigurationsänderung darunter.
- Negativ, akzeptiert: Die Kante `stream` → `outbound` gilt für **ganz**
  `port/outbound`. Benutzt der Stream dort etwas anderes als `SchemaStorePort`,
  sieht das nur das Review.
- Negativ, akzeptiert: Die vier Testdateien sind von **allen** Schichten-Regeln
  frei.
- Neutral: Importe zwischen Driving und Driven heißen im Befund
  `wrong-direction` statt `lateral-adapter`. Ungemeldet bleiben wie zuvor Importe
  zwischen Adaptern derselben Schicht (`http` → `grpc`) und ein Driven Adapter,
  der einen Inbound Port importiert.
- Neutral: In `port/outbound` heißt ein Wanduhr-Befund `forbidden-construct` statt
  `port-impurity`.
- Folgepflicht: ein eigener Slice setzt Entscheidung 3 bis 5 um, nach dem Slice zu
  `ADR-0165`. Bis dahin gilt die Regel als Review-Prüfpflicht.

## Fitness Function (falls maschinell prüfbar)

Gemessen mit a-check v0.26.0 (`dee4e097…`) auf Kopien von `74b64b20`. Die Kopie
trägt Entscheidung 3 im Go-Code und die Zielfassung von `.a-check.yml` samt dem
Block aus `ADR-0165`. Eine Mutation ist eine eingebaute Go-Datei mit dem
genannten Import oder Aufruf; rot heißt Exit 1. „Vorher“ ist die
Schicht-Konfiguration vor dieser ADR mit demselben Block.

| Tooling | Regel | Make-Target |
|---|---|---|
| a-check, Bestand | **Gemessen:** `gesamt: 0 Befund(e)`, Exit 0. `go build ./...` und die Tests unter `internal/adapters/driving` und `internal/application` enden mit Exit 0 | `make a-check` |
| a-check `wrong-direction` | **Gemessen**, rot: `port/outbound` importiert in `driving/http`, `driving/grpc` und einem neuen Verzeichnis unter `driving`. Vorher blieben alle drei grün. Andere Pfade unter `driving`: *hergeleitet* aus dem Glob | `make a-check` |
| a-check, Ausnahme | **Gemessen**, grün: derselbe Import in `replication/receive` und `replication/mapper`. Ohne die Kante `stream` → `outbound`: vier Befunde im Bestand | `make a-check` |
| a-check `forbidden_constructs` | **Gemessen**, rot: `time.Now()` je in `port/outbound`, `port/inbound`, `port/logport`, `usecase/capture`; der Import von `time` in `domain/model`. Ohne die Zeile `outbound` bleibt `time.Now()` in `port/outbound` grün | `make a-check` |
| a-check, kein Verlust | **Gemessen** an 36 Mutationen quer durch die Schichten: Jede, die vorher rot war, ist weiter rot. Andere Importpaare: *hergeleitet* aus den Kanten | `make a-check` |

## Re-Evaluierungs-Trigger

- Ein zweiter Ort braucht dieselbe Re-Versionierung, oder der Replication Stream
  braucht einen weiteren Outbound Port. Dann Option C neu abwägen.
- Eine fünfte Testdatei soll in `composition_root`. Dann prüfen, ob die
  Fehlerwerte in ein gemeinsames Paket gehören.

Andernfalls permanent.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-24 | Accepted — Nutzer-Entscheidung für Option B | [`ADR-0042`](0042-transport-typen-am-port.md) |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
