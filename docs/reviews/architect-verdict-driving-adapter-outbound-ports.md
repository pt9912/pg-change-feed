# Architect-Verdikt — Driving Adapter importieren `port/outbound`

**Datum:** 2026-12-24 · **Stand:** `74b64b20` (Go-Code gleich `03a173d4`) ·
**Rolle:** Architect (Modul 8) · **Rolleninhaber:** pt9912 (Architect-Agent im
Auftrag) · **Anlass:** Nebenfund der a-check-Klärung,
[Verdikt zu v0.26.0](architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen.md).

**Bezug:** [`ADR-0042`](../plan/adr/0042-transport-typen-am-port.md) ·
[`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md) ·
[`ADR-0015`](../plan/adr/0015-schema-evolution.md) ·
[`ADR-0024`](../plan/adr/0024-observability-ausserhalb-der-domain.md) ·
[`ADR-0116`](../plan/adr/0116-backfill-schema-version-referenz-reichweite.md).

**Ergebnis: Der Bestand weicht vom Wortlaut ab, und keine Entscheidung deckt das.
Zwölf der 13 Dateien nutzen den Port für Logging, das ist harmlos. Es gibt genau
einen echten Umgehungsweg: der Replication Stream liest und schreibt
Schema-Versionen direkt über `SchemaStorePort`.** Dieses Verdikt entscheidet
nichts; die Optionen in §3 liegen beim Nutzer.

## 1. Was wird importiert, und wofür?

**Verdikt: 13 echte Importe unter 19 Nicht-Test-Dateien, dazu 9 Testdateien.**
Gemessen mit `git grep` auf Importzeilen und auf `outbound.<Symbol>`.

| Symbol | Dateien (ohne Tests) | Art |
|---|---|---|
| `LogPort`, `NoopLog` | alle außer `replication/mapper/mapper.go` (12) | Logging, ohne Einfluss auf ein Ergebnis |
| `SchemaStorePort`, `ErrSchemaVersionUnknown` | `mapper.go`; `replication/receive/receive.go` reicht den Port nur durch | Persistenz: Lesen und Schreiben |

- **Der Umgehungsweg.** `Assembler.observeRelation` ruft `CurrentVersion`,
  `TableSchema` und an zwei Stellen `RegisterVersion`. Es entscheidet dabei, ob
  eine Relation unverändert, kompatibel erweitert oder unzulässig ist. Das ist
  Anwendungslogik mit Persistenzwirkung, ohne Inbound Port und Use Case.
- **Was er nicht berührt.** Changes und Quell-Bestätigung laufen über
  `CaptureInboundPort` und `IdleConfirmationInboundPort`; `ChangeStorePort` und
  `ReplicationAckPort` benutzt kein Driving Adapter. Der Pfad existiert nur an
  dieser Stelle, es gibt keine zweite, abweichende Umsetzung in einem Use Case.
  Ein Fehlverhalten ist nicht gefunden; der Mangel liegt in der Struktur.
- **HTTP und gRPC** umgehen keinen Use Case. Ihre Tests benutzen zusätzlich
  Fehlerwerte und einen DTO aus `port/outbound`.

## 2. Deckt eine Entscheidung das?

**Verdikt: nein, für beide Fälle nicht.**

- [`ADR-0042`](../plan/adr/0042-transport-typen-am-port.md) §Fitness Function
  beschränkt `adapters/driving` auf `port/inbound` und `domain` und nennt
  `make a-check` als Prüfer. Der Prüfer leistet das nicht: `.a-check.yml` führt
  beide Port-Seiten in einer Schicht, der Lauf über den Bestand endet mit Exit 0.
- [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md) hält
  „Driving nur über Inbound-Ports“ als Regel fest.
  [`spec/architecture.md`](../../spec/architecture.md) §2 erlaubt der Schicht
  Driving allein die Inbound Ports.
- [`ADR-0015`](../plan/adr/0015-schema-evolution.md) verlangt `SchemaStorePort` als
  Outbound Port und sagt nicht, dass ein Driving Adapter ihn ruft.
  [`ADR-0116`](../plan/adr/0116-backfill-schema-version-referenz-reichweite.md)
  nennt `observeRelation` als Schreiber, aber als Befund im Kontext, nicht als
  Erlaubnis. [`ADR-0024`](../plan/adr/0024-observability-ausserhalb-der-domain.md)
  hält Logging-Frameworks in Driven Adapters und regelt den Import nicht.
- [`ADR-0081`](../plan/adr/0081-changes-lesen-ueber-die-http-api.md) verwirft
  denselben Weg für den HTTP-Adapter ausdrücklich.
- **Reviews.** [`review-slice-003`](review-slice-003.md) F-8 benennt die Lücke des
  Sensors vorab. Plan, Review und Verifikation des einführenden `slice-032`
  (Archiv der `welle-10`) nennen die Regel nicht; sie melden a-check mit
  0 Befunden.

Der Wortlaut ist auch bei `port/apiauth` und `port/apifault` zu eng: beide Pakete
sind für die Driving Adapter gemacht, und die Regel nennt sie nicht.

## 3. Optionen

| | Inhalt | Aufwand | Risiko |
|---|---|---|---|
| **A** | Folge-ADR: Driving darf Logging, `apiauth` und `apifault` benutzen, der Replication Stream zusätzlich `SchemaStorePort`; sonst nur Inbound Ports. Kein Code. | eine ADR | Die Regel bleibt Lese-Handlung. An `slice-032` hat das Lesen sie nicht gefangen. |
| **B (Empfehlung)** | Inhalt von A, dazu die Maschinenform: `LogPort` und `NoopLog` in ein eigenes Paket, in `port/outbound` ein Alias; `.a-check.yml` trennt Outbound Ports und Driving Adapter. | eine ADR und ein kleiner Slice | gering, kein Verhalten ändert sich |
| **C** | B, und die Re-Versionierung wandert hinter einen neuen Inbound Port mit Use Case; der Stream verliert die Ausnahme. | ADR und eigener, größerer Slice | Umbau im Erfassungspfad: Fehlerklasse `schema`, Bindungsstand und Nebenläufigkeit müssen gleich bleiben |

Ein Interface im Mapper statt des Imports ist keine Option: Der Import
verschwände, der Zugriff bliebe.

**Probe zu B** (Kopie des Baums, a-check v0.26.0, Toolchain-Image des Repos):

- Nur die Kante geschärft, Code unverändert: 23 Befunde, davon 22 in den
  Driving Adaptern und einer in `administrationrequest_test.go` (Driven, Test).
- Mit Log-Paket und Alias: 19 Go-Dateien geändert, die Driven Adapter bleiben
  unberührt; `go build ./...` und die Tests der Driving Adapter und der
  Application enden mit Exit 0. Es bleiben vier Befunde, alle in Tests von HTTP
  und gRPC.
- Diese Tests als `composition_root` geführt: 0 Befunde. Ein zusätzlicher Import
  von `port/outbound` in `http/readchanges.go`: `wrong-direction`, Exit 1. Erprobt
  an dieser einen Stelle; für die übrigen Dateien unter `http` und `grpc`
  hergeleitet aus dem gemeinsamen Glob.

**Grenzen von B.** Die Ausnahme des Streams gilt in a-check für das ganze Paket
`port/outbound`, nicht nur für `SchemaStorePort`; diese Feinheit bleibt im Review.
Tests als `composition_root` sind von allen Schichten-Regeln frei. Ein neuer
Driving Adapter braucht einen Eintrag in den Globs.

**Empfehlung: B.** Der Nutzen ist konkret: Ein HTTP- oder gRPC-Endpunkt, der einen
Use Case überspringt, wird rot, und die Aussage der ADR über ihren Prüfer stimmt
wieder. C lohnt derzeit nicht, weil der Pfad einen einzigen Ort hat und kein
Fehlverhalten vorliegt. Trigger für C, in der Folge-ADR zu nennen: Ein zweiter
Ort braucht dieselbe Re-Versionierung, oder der Stream braucht einen weiteren
Outbound Port außer Logging.

## Was zu entscheiden ist

1. A, B oder C. Alle drei brauchen eine Folge-ADR mit teilweisem `Supersedes` der
   Fitness-Zeile von [`ADR-0042`](../plan/adr/0042-transport-typen-am-port.md); sie
   entsteht erst nach der Wahl.
2. Bei A und B nimmt [`spec/architecture.md`](../../spec/architecture.md) §2 die
   Ausnahmen in die Zeile der Schicht Driving auf. Bis dahin gilt der Wortlaut;
   neuer Code in Driving Adaptern fügt keinen weiteren Outbound Port hinzu.

Kein laufender Slice wartet auf diese Entscheidung.
