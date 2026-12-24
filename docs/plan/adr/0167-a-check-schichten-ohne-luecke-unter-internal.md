# ADR-0167: a-check ordnet jeden Pfad unter `internal/` einer Schicht zu und trennt Inbound von Outbound Ports

**Status:** Accepted — Supersedes
[`ADR-0166`](0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
(nur die Schichtenliste in Entscheidung 4 sowie in §Fitness Function die Zahl
„vier Befunde“ und die Zeile „kein Verlust“) · Supersedes
[`ADR-0057`](0057-http-grpc-api.md) Teilfrage 4,
[`ADR-0061`](0061-http-sse-zusaetzlich-zu-grpc.md) Teilfrage 2,
[`ADR-0130`](0130-grpc-verwaltungs-api-neun-rpcs.md) und
[`ADR-0131`](0131-grpc-readchanges-zehnter-rpc.md) (in allen vieren nur der Satz,
der HTTP- oder gRPC-Adapter importiere „ausschließlich“ Inbound Ports und
Domain-Typen; was er importieren darf, sagt `ADR-0166` Entscheidung 1). Alles
Übrige bleibt in Kraft.

**Datum:** 2026-12-24

**Autor:** pt9912 (Architect-Rolle, Modul 8)

**Bezug:**
[`ADR-0166`](0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) ·
[`ADR-0165`](0165-wanduhr-verbot-maschinell-ueber-a-check.md) (Wanduhr-Verbot) ·
[`ADR-0076`](0076-beispiel-clients-examples-oeffentlicher-draht-vertrag.md)
(erzeugte Vertragsfläche `gen/**`) ·
[`ADR-0068`](0068-wegwerf-clients-begrenzte-import-berechtigung.md)
(Import-Berechtigungen brauchen eine ADR)

**Schärft:** [`architecture.md §2`](../../../spec/architecture.md) (Schichten
und Constraints)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md`
§Ziel-Form: ADR (MADR).

---

## Kontext

Die Schichten aus `ADR-0166` Entscheidung 4 decken unter `internal/adapters/` nur
`driving/` und `driven/`. Ein Paket daneben, etwa `internal/adapters/pgutil`, hat
keine Schicht mehr. Use Case, Domain und Driving Adapter dürfen es importieren,
ohne dass `make a-check` rot wird; mit der Konfiguration davor war das ein Befund.
Die Zeile „kein Verlust“ in `ADR-0166` stimmt deshalb nicht.

Das Review nennt weitere Abweichungen: Der Replication Stream und die Driven
Adapter dürfen `gen/**` nicht mehr importieren, obwohl `ADR-0166` Entscheidung 1
und `ADR-0076` es erlauben. Ein Inbound Port kann einen Outbound Port per Alias
an einen HTTP-Endpunkt weiterreichen. Und das Wanduhr-Verbot gilt nach `ADR-0165`
für ganz `internal/application/**`, geprüft wird es nur unter `port/` und
`usecase/`.

Vier ältere ADRs beschränken den HTTP- oder gRPC-Adapter außerdem noch auf Inbound
Ports und Domain-Typen. Seit `ADR-0166` sind auch `gen/**`, `apiauth`, `apifault`
und `logport` erlaubt.

## Entscheidung

1. **Kein Pfad unter `internal/` ist ohne Schicht.** Drei Auffangschichten nehmen
   auf, was keine eigene hat: `adapters` für `internal/adapters/**`, `application`
   für `internal/application/**` und `internal` für `internal/**`. Sie haben
   **keine Kante**. Wer ein neues Paket mit den übrigen Schichten verbinden will,
   ordnet es einer Schicht zu.
2. **Inbound Ports sind eine eigene Schicht `inbound`.** Inbound und Outbound Ports
   importieren einander nicht.
3. **Das Wanduhr-Verbot aus `ADR-0165` hat je eine Zeile für `application` und
   `inbound`.** Damit gilt es in ganz `internal/application/**`.
4. **`stream` und `driven` haben die Kante auf `contract`** (`gen/**`), wie
   `driving`.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts ändern, den Verlust als Grenze nennen | keine Arbeit | ein Hilfspaket mit `pgx` erreicht die Use Cases unbemerkt; `make a-check` prüft weniger als zuvor |
| B — nur die Auffangschicht `adapters` | kein Verlust in der Matrix | `internal/util` oder `internal/application/helper` bleiben derselbe Umweg |
| C — nur die Auffangschicht `internal` | zwei Schichten weniger | `internal/util` → `internal/adapters/pgutil` war ein Befund und wäre keiner mehr (gemessen) |
| D — `adapters` und `internal`, dazu das Wanduhr-Verbot für `internal` | eine Schicht weniger | verbietet die Wanduhr auch außerhalb von `internal/application`, etwa in `internal/util`; das verlangt `ADR-0165` nicht |
| **E — drei Auffangschichten und `inbound` (gewählt)** | kein Verlust in der Matrix; das Wanduhr-Verbot gilt genau dort, wo `ADR-0165` es verlangt | vier Schichten mehr in `.a-check.yml` |

## Konsequenzen

- Positiv: Ein Import von `internal/bootstrap` aus einer anderen Schicht wird
  gemeldet. Das war bisher eine Review-Prüfpflicht, auch für `examples/**`.
- Negativ, akzeptiert: Ein neues Paket unter `internal/`, das andere Schichten
  benutzt oder von ihnen benutzt wird, braucht eine Zeile in `.a-check.yml`.
- Negativ, akzeptiert: Ein Alias in `apiauth`, `apifault` oder `logport` kann einen
  Outbound Port weiterhin weiterreichen, ebenso jedes weitere Paket direkt unter
  `port/`. `apifault` braucht die Outbound Ports für seine Klassifikation. Das
  bleibt Review-Prüfpflicht.
- Folgepflicht: `slice-driving-adapter-outbound-trennung` setzt Konfiguration und
  Vertrag um.

## Fitness Function (falls maschinell prüfbar)

Gemessen mit a-check v0.26.0 (`dee4e097…`) auf Kopien von `ffa226c0`. Die Matrix
besteht aus 1677 eingebauten Go-Dateien: 39 Verzeichnisse importieren je die 38
anderen, `pgx` und `net/http` und rufen `time.Now`, `time.Since` und `time.Until`
auf. „Vorher“ ist `.a-check.yml` aus `65ac11a0`. Rot heißt Befund.

| Tooling | Regel | Make-Target |
|---|---|---|
| a-check, Bestand | **Gemessen:** `gesamt: 0 Befund(e)`, Exit 0 | `make a-check` |
| a-check, kein Verlust | **Gemessen** an der Matrix: Jede Datei, die vorher rot war, ist weiter rot (vorher 789, jetzt 1096). Andere Importpaare: *hergeleitet* aus Globs und Kanten | `make a-check` |
| a-check, Auffangschicht | **Gemessen**, rot: `internal/adapters/pgutil` importiert in `usecase/capture`, `domain/model`, `driving/http` und `driven/natsstream`, je einzeln. Mit den Schichten aus `ADR-0166` sind alle vier grün | `make a-check` |
| a-check, Ports getrennt | **Gemessen**, rot: `type Store = outbound.SchemaStorePort` in `port/inbound`. Grün bleibt derselbe Alias in `apiauth`, `apifault` und `logport` | `make a-check` |
| a-check, Ausnahme des Streams | **Gemessen:** Ohne die Kante `stream` → `outbound` drei Befunde im Bestand, in `mapper.go`, `mapper_test.go` und `receive.go` | `make a-check` |
| a-check `forbidden_constructs` | **Gemessen**, rot: die drei Wanduhr-Aufrufe in `port/inbound` und in `internal/application/helper`. Ohne die Zeile `inbound` oder `application` bleibt `time.Now()` dort grün. In `internal/util` bleibt es erlaubt | `make a-check` |

## Re-Evaluierungs-Trigger

- Ein Paket unter `internal/` gehört zu keiner Schicht aus `architecture.md` §2 und
  soll trotzdem von mehreren benutzt werden. Dann ist die Sicht zu ergänzen.

Andernfalls permanent.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-24 | Accepted — Anlass: Befunde F-1 bis F-4 sowie N-1 und N-2 der Reviews zu `slice-driving-adapter-outbound-trennung` | [`ADR-0166`](0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
