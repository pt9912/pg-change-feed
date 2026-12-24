# Architect-Verdikt — Vorgabe zur Umsetzung von ADR-0166 (Driving Adapter ohne Outbound Ports)

**Datum:** 2026-12-24 · **Stand:** `7d33aaf8` (Go-Code gleich `74b64b20`) ·
**Rolle:** Architect (Modul 8) · **Rolleninhaber:** pt9912 (Architect-Agent im
Auftrag) · **Anlass:** Nutzer-Entscheidung für Option B aus dem
[Verdikt zu Driving Adaptern](architect-verdict-driving-adapter-outbound-ports.md).

**Bezug:** [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) ·
[`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md).

**Zweck:** Dieser Text geht wörtlich an Planner und Implementer. Den Slice-Plan
schreibt der Planner, den Code der Implementer.

## 1. Schnitt

- **Name:** `slice-driving-adapter-outbound-trennung`, wellenlos.
- **Voraussetzung:** `slice-acheck-wanduhr-verbot` liegt in `done/`. Beide ändern
  `.a-check.yml` und `harness/sensors/a-check.md`; die Texte unten enthalten den
  Stand jenes Slice schon.
- **Vor** `slice-spec-festlegungen-code-gates`, weil jener den Vertrag misst.
- **Liefer-Punkte (3):** Log-Paket mit Alias · getrennte Schichten in
  `.a-check.yml` · Vertrag und Index.
- **Nicht im Slice:** die Re-Versionierung in `replication/mapper/mapper.go`
  (Option C, nicht gewählt) · ein Verbot für Driven Adapter, Inbound Ports zu
  importieren (andere Regel) · Änderungen an Driven Adaptern, Use Cases oder
  Bootstrap (der Alias macht sie unnötig) · `spec/architecture.md` (mit
  `ADR-0166` schon nachgezogen).

## 2. Dateien

**Go, 19 Dateien** (gezählt an der Probe):

| Datei | Änderung |
|---|---|
| `internal/application/port/logport/log.go` | neu: `LogPort`, `NoopLog` und `noopLog`, unverändert aus `port/outbound/log.go`; dazu ein Paket-Kommentar |
| `internal/application/port/outbound/log.go` | nur noch zwei Aliase (Text in §3) |
| `internal/adapters/driving/grpc/`: `administration.go`, `server.go`, `errorinfo_test.go`, `server_test.go` | Import `outbound` → `logport` |
| `internal/adapters/driving/grpc/administration_test.go` | Import `logport` zusätzlich; `outbound` bleibt für die Fehlerwerte |
| `internal/adapters/driving/http/`: `consumer.go`, `diagnose.go`, `errors.go`, `readchanges.go`, `registerconsumer.go`, `retention.go`, `server.go`, `sse.go`, `verwaltung.go`, `errors_test.go` | Import `outbound` → `logport` |
| `internal/adapters/driving/replication/receive/receive.go` | Import `logport` zusätzlich; `outbound` bleibt für `SchemaStorePort` |
| `internal/adapters/driving/replication/receive/seam_test.go` | Import `outbound` → `logport` |

In allen Dateien unter `driving` wird `outbound.LogPort` zu `logport.LogPort` und
`outbound.NoopLog` zu `logport.NoopLog`, auch in Kommentaren.
`port/outbound/log_test.go` bleibt, wo es ist: Es prüft den Alias und über ihn das
neue Paket. `mapper.go` ändert sich nicht.

**Übrige, 3 Dateien:** `.a-check.yml` · `harness/sensors/a-check.md` ·
`harness/README.md`.

## 3. Textblöcke

### `internal/application/port/outbound/log.go`, vollständig

```go
package outbound

import "github.com/pt9912/pg-change-feed/internal/application/port/logport"

// LogPort und NoopLog sind Aliase auf `logport`: Driving Adapter importieren
// jenes Paket, Driven Adapter, Use Cases und Bootstrap dieses (`ADR-0166`).
type LogPort = logport.LogPort

var NoopLog = logport.NoopLog
```

### Paket-Kommentar in `logport/log.go`

```go
// Package logport trägt das Betriebs-Logging als Fähigkeit für beide
// Adapter-Seiten. Es steht neben `port/outbound`, weil Driving Adapter jenes
// Paket nicht importieren (`ADR-0166`).
package logport
```

### `.a-check.yml`, vollständig

```yaml
# .a-check.yml — Architektur-Regeln für a-check (Modul: hexagonale Schichten).
# Die Schichten/Edges bilden die Sicht-Stratum-Constraints ab
# (spec/architecture.md §1/§2; ADR-0002) — die Maschinenform der
# Abhängigkeitsregel.
# Gerüst: `a-check --print-config`; strikt dekodiert — unbekannte Schlüssel
# brechen mit Exit 2 ab.
version: 1
languages:
  go: ["**/*.go"]
# Liegt eine Datei unter mehreren Globs, zählt der längste Pfad-Präfix.
layers:
  domain:   ["internal/domain/**"]
  # `ports` trägt jedes Paket unter `port/` außer den Outbound Ports: die
  # Inbound Ports, `apiauth`, `apifault` und `logport`.
  ports:    ["internal/application/port/**"]
  outbound: ["internal/application/port/outbound/**"]
  app:      ["internal/application/usecase/**"]
  # `stream` ist der Replication Stream, der einzige Driving Adapter mit einer
  # Kante nach `outbound` (ADR-0166). Jeder andere Pfad unter `driving/`, auch
  # ein neuer, gehört zu `driving`.
  driving:  ["internal/adapters/driving/**"]
  stream:   ["internal/adapters/driving/replication/**"]
  driven:   ["internal/adapters/driven/**"]
  # `tooling` ist keine Komponente der Sicht (§2), sondern die Gate-Scope-
  # Gruppe des Go-Codes unter `tools/**`, der keinen Hexagon-Layer bildet.
  # `tools/harness/**` trägt die Wegwerf-Clients: Sie sprechen den
  # gRPC-Stream über den erzeugten Protokoll-Stub der Vertragsfläche
  # (`gen/cdc/stream/v1`, Gruppe `contract`) real über das Netz an und
  # verdrahten nichts (ADR-0076). `tools/schema/rolloutguard/` liest
  # ausschließlich den `--plan-only`-Report von `make schema-rollout` und
  # importiert keine andere Schicht.
  tooling:  ["tools/harness/**", "tools/schema/**"]
  # `examples` ist keine Komponente der Sicht (§2), sondern die Gate-Scope-
  # Gruppe der öffentlichen Beispiel-Clients unter `examples/**`
  # (ADR-0079). Ihre Clients benutzen ausschließlich die
  # Standardbibliothek und öffentliche Fremdmodule: `examples/http-client`
  # ruft den `reader`-Endpunkt `GET /tables` an, `examples/sse-client` den
  # Endpunkt `GET /changes/stream`, `examples/grpc-client` öffnet den
  # Server-Stream `ChangeStream/StreamChanges` über den erzeugten Protokoll-
  # Stub der Vertragsfläche (`gen/cdc/stream/v1`, Gruppe `contract`), und
  # `examples/nats-client` spricht das Wecksignal über
  # `github.com/nats-io/nats.go` samt nachfolgender HTTP-Abfrage an, und
  # `examples/nats-stream-client` abonniert über dasselbe
  # Fremdmodul den dritten, vollinhaltstragenden Zustellweg. Ein Import aus
  # `internal/**` in `examples/**` bleibt `wrong-direction`.
  examples: ["examples/**"]
  # `contract` ist keine Komponente der Sicht (§2), sondern die Gate-Scope-
  # Gruppe der erzeugten Vertragsfläche unter `gen/**` (ADR-0076): der aus
  # den `.proto`-Quellen erzeugte Go-Code liegt an einem öffentlichen Pfad,
  # damit `driving`, `tooling` und `examples` ihn referenzieren können, ohne
  # einander zu referenzieren.
  contract: ["gen/**"]
edges:
  # Abhängigkeiten zeigen nach innen (ADR-0002): Ports und Use Cases
  # referenzieren die Domain; Adapter referenzieren Ports und Domain-Typen
  # (Mapper übersetzen) — nicht umgekehrt.
  - {from: ports,    to: domain}
  - {from: outbound, to: domain}
  # `apifault` klassifiziert Fehlerwerte der Outbound Ports; `outbound` führt
  # `LogPort` und `NoopLog` als Alias auf `logport`.
  - {from: ports,    to: outbound}
  - {from: outbound, to: ports}
  - {from: app,      to: domain}
  - {from: app,      to: ports}
  - {from: app,      to: outbound}
  # Die Kante `driving` → `outbound` gibt es nicht: Ein Driving Adapter spricht
  # über Inbound Ports. `stream` → `outbound` gilt für das ganze Paket, erlaubt
  # ist dort nur `SchemaStorePort` samt seinen Fehlerwerten (ADR-0166).
  - {from: driving,  to: ports}
  - {from: driving,  to: domain}
  - {from: stream,   to: ports}
  - {from: stream,   to: outbound}
  - {from: stream,   to: domain}
  - {from: driven,   to: ports}
  - {from: driven,   to: outbound}
  - {from: driven,   to: domain}
  # Den erzeugten Protokoll-Stub benutzen der gRPC-Adapter, der Wegwerf-Client
  # `tools/harness/grpcclient` und `examples/grpc-client`. `tooling` hat keine
  # Kante auf eine Schicht unter `internal/**`; ein solcher Import bleibt
  # `wrong-direction`.
  - {from: driving,  to: contract}
  - {from: tooling,  to: contract}
  - {from: examples, to: contract}

# Wanduhr (`ADR-0165`): Ports und Use Cases lesen die Zeit über den
# `ClockPort`, die Domain importiert `time` nicht. Die Muster sind Text: ein
# Alias-Import (`import t "time"`) in Ports oder Use Cases bleibt ungemeldet.
# `outbound` ist eine eigene Schicht und braucht deshalb die eigene Zeile.
forbidden_constructs:
  domain: ['"time"']
  ports: ["time.Now", "time.Since", "time.Until"]
  outbound: ["time.Now", "time.Since", "time.Until"]
  app: ["time.Now", "time.Since", "time.Until"]

# Composition Root (`ADR-0026`): die Verdrahtung konkreter Adapter lebt in
# `internal/bootstrap` und `cmd` — und in den Verdrahtungs-Tests, die
# denselben Aufbau als Test tragen (MVP-Integrationstest gegen die
# Compose-Umgebung, `test/integration`).
# Die vier Testdateien verdrahten nichts: Sie geben Fehlerwerte der Outbound
# Ports in ihre Fakes und sind hier von allen Schichten-Regeln ausgenommen
# (ADR-0166).
composition_root:
  - "internal/bootstrap/**"
  - "cmd/**"
  - "test/integration/**"
  - "internal/adapters/driving/grpc/administration_test.go"
  - "internal/adapters/driving/http/diagnose_test.go"
  - "internal/adapters/driving/http/errorcode_test.go"
  - "internal/adapters/driving/http/readchanges_test.go"
markers:
  ignore_symbols: []
```

Die Adapter-Schichten bekommen **kein** `role: adapter`: a-check meldet sonst die
Importe zwischen `decode`, `mapper` und `receive` (12 Befunde, gemessen).

### `harness/sensors/a-check.md`

§Vertrag, der Teil ab „Abhängigkeiten zeigen nach innen“, wird ersetzt durch:

```text
Abhängigkeiten zeigen nach innen, Driving und Driven Adapter importieren
einander nicht, und Driving Adapter importieren keine Outbound Ports; allein der
Replication Stream darf es (`wrong-direction`, `ADR-0166`). Domain, Ports und Use
Cases lesen die Wanduhr nicht direkt (`forbidden-construct`, in der Schicht
`ports` `port-impurity`; `ADR-0165`). Dateien unter `composition_root` sind von
diesen Regeln ausgenommen, darunter vier einzeln genannte Tests der HTTP- und
gRPC-Adapter.
```

§Grenze Punkt 3 wird ersetzt durch:

```text
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Schicht (`http` und `grpc`, oder
   zwei Driven Adapter); ein Driven Adapter, der einen Inbound Port importiert;
   ein anderer Outbound Port als `SchemaStorePort` im Replication Stream; ein
   Import von `internal/bootstrap`; ein Import einer anderen Schicht in
   unüblicher Schreibweise, etwa als Rohstring oder hinter `;`. Das
   Wanduhr-Verbot sucht die Muster aus `.a-check.yml` als Text je Zeile, ohne
   Kommentare; Importe und Symbole kennt es nicht. Ungemeldet bleibt deshalb
   jede Schreibweise, in der das Muster nicht zusammenhängend dasteht, etwa ein
   Rohstring-Import von `time` in der Domain, ein Alias, ein Punkt-Import oder
   ein Umbruch nach `time.` in Ports und Use Cases. Diese Fälle bleiben
   Review-Prüfpflicht. Umgekehrt wird jeder Text gemeldet, der das Muster
   enthält, etwa ein Zeichenketten-Literal oder `uptime.Now`.
```

§Bindung nennt zusätzlich `ADR-0166` als Link; im Text des Vertrags werden beide
ADR-Kennungen verlinkt.

### `harness/README.md` §Sensors, Zeile `make a-check`

Der Vertrag bleibt, wie `slice-acheck-wanduhr-verbot` ihn setzt. Die Bindung nennt
zusätzlich:

```text
[`ADR-0166`](../docs/plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
```

## 4. DoD

1. `LogPort` und `NoopLog` stehen in `port/logport`, `port/outbound` führt beide
   als Alias. Unter `internal/adapters/driving` importieren außer `mapper.go` und
   `receive.go` nur noch fünf Testdateien `port/outbound`: die vier aus
   `composition_root` und `mapper_test.go`. `make test` Exit 0.
2. `make a-check` am Bestand: Exit 0, `gesamt: 0 Befund(e)`. Auf einer Kopie im
   Scratchpad rot gesehen: `port/outbound` importiert in einer Datei unter
   `driving/http` und in einer unter `driving/grpc` (`wrong-direction`), und
   `time.Now()` in `port/outbound` (`forbidden-construct`).
3. `harness/sensors/a-check.md` und `harness/README.md` tragen die Texte aus §3.
4. `make gates` Exit 0. Der Suchlauf nach den bewegten Eigenschaften
   (`adapters → ports`, `lateral-adapter`, `app-impurity`, `outbound.LogPort`,
   `outbound.NoopLog`) steht im Plan.

## 5. Probe

a-check v0.26.0 (`dee4e097…`), Kopien von `74b64b20` mit dem Go-Umbau aus §2, soweit
nicht anders genannt. Die Konfiguration war die Datei aus §3.

| Lauf | Ergebnis |
|---|---|
| Bestand | Exit 0, `gesamt: 0 Befund(e)` |
| `go build ./...`; Tests unter `internal/adapters/driving` und `internal/application`; `gofmt -l internal` | Exit 0, keine Datei gemeldet |
| `port/outbound` in `driving/http`, `driving/grpc`, neues Verzeichnis unter `driving` | je `wrong-direction`, Exit 1; vor der Trennung Exit 0 |
| `port/outbound` in `replication/receive`, `replication/mapper` | Exit 0 (Ausnahme) |
| Bestand ohne Kante `stream` → `outbound` | 4 Befunde, Exit 1 |
| `time.Now()` in `port/outbound` | `forbidden-construct`, Exit 1; ohne die Zeile `outbound` Exit 0 |
| `time.Now()` in `port/inbound`, `port/logport`, `usecase/capture`; Import von `time` in `domain/model` | je Exit 1 |
| 36 Mutationen, Konfiguration mit und ohne Trennung (ohne: unveränderter Go-Baum) | jede vorher rote ist weiter rot |
| Import eines Adapters der anderen Seite, hinter `;` oder als Rohstring, in `domain/model`, `port/outbound`, `usecase/capture`, `driving/http`, `driven/natsstream` | kein Befund; vor dem `;` je `wrong-direction`, Exit 1 (`natsstream` dort nicht gefahren) |
| `time` in `domain/model`: hinter `;`, als Punkt-Import, als Literal `"time"` | je Exit 1; als Rohstring kein Befund |
| `port/inbound`, `port/outbound`, `usecase/capture`: Aufruf über Alias oder Punkt-Import | kein Befund |
| dieselben drei: Literal mit `time.Now`, `time.Since`, `time.Until` | je Exit 1 |
| `port/outbound`, `usecase/capture`: Umbruch nach `time.`; `time.Now()` im Kommentar | kein Befund |
| dieselben zwei: `uptime.Now()` | je Exit 1 |
| `pgx` in Domain, `port/outbound`, `usecase/capture`; `http` → `grpc`; `natsstream` → `natsnotify` und → `port/inbound`; `internal/bootstrap` aus fünf Schichten | kein Befund |

`make gates` und `make coverage-gate` liefen für die Probe nicht.
