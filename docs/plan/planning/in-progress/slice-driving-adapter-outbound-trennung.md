# Slice driving-adapter-outbound-trennung: Driving Adapter ohne Outbound Ports, geprüft von `make a-check`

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

**Bezug:** [`ADR-0166`](../../adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
(Folgepflicht: Entscheidung 3 bis 5),
[`ADR-0167`](../../adr/0167-a-check-schichten-ohne-luecke-unter-internal.md)
(Schichten ohne Lücke unter `internal/`, Inbound und Outbound Ports getrennt),
[`ADR-0168`](../../adr/0168-auffangschicht-application-und-import-saetze-der-api-adapter.md)
(Wanduhr-Verbot in ganz `internal/application/`),
[`ADR-0165`](../../adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)
(Wanduhr-Verbot in derselben Konfiguration),
[`ADR-0041`](../../adr/0041-a-check-maschinenform-architekturpruefung.md),
[`ADR-0042`](../../adr/0042-transport-typen-am-port.md). Keine `LH-*`-Anforderung
ist berührt.

**Berührte Spec-Stellen:** [`ARC-005`](../../../../spec/architecture.md) ·
[`architecture.md §2`](../../../../spec/architecture.md) — nur gehalten, der Text
ist mit der ADR nachgezogen.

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

**Ziel:** Ein HTTP- oder gRPC-Endpunkt, der einen Outbound Port importiert, macht
`make a-check` rot; kein Verhalten des Servers ändert sich.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Die Re-Versionierung in `replication/mapper/mapper.go`** — Bestand: Option C
  ist nicht gewählt; der Replication Stream behält seine Ausnahme.
- **Ein Verbot für Driven Adapter, Inbound Ports zu importieren** — ein anderer
  Vorgang mit anderer Regel; der Vertrag nennt die Lücke als Grenze.
- **Driven Adapter, Use Cases und Bootstrap** — Schicht-Abgrenzung: der Alias in
  `port/outbound` macht eine Änderung dort unnötig.
- **`spec/architecture.md`** — mit
  [`ADR-0166`](../../adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
  schon nachgezogen.
- **Die Festlegung von `make a-check` im Pflichtenheft** —
  `slice-spec-festlegungen-code-gates`; er misst den Vertrag, den dieser Slice
  ändert.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Log-Paket mit Alias (Liefer-Punkt 1).** `LogPort` und `NoopLog` stehen in
      `port/logport`, `port/outbound` führt beide als Alias. Unter
      `internal/adapters/driving` importieren außer `mapper.go` und `receive.go` nur
      noch fünf Testdateien `port/outbound`: die vier aus `composition_root` und
      `mapper_test.go`. `make test` Exit 0. Beleg: §7, Läufe 1 bis 3; Suchlauf §3.
- [x] **Getrennte Schichten (Liefer-Punkt 2).** `make a-check` am Bestand: Exit 0,
      `gesamt: 0 Befund(e)`. Auf einer Kopie im Scratchpad rot gesehen:
      `port/outbound` importiert in einer Datei unter `driving/http` und in einer
      unter `driving/grpc` (`wrong-direction`), und `time.Now()` in `port/outbound`
      (`forbidden-construct`). Beleg: §7, Lauf 8 und Mutationen, an der
      Konfiguration aus `66d02a8a`.
- [x] **Vertrag und Index (Liefer-Punkt 3).** `harness/sensors/a-check.md` und
      `harness/README.md` tragen die Texte aus §3. Beleg: Commits `512db5e1`,
      `d7bc6495`, `66d02a8a` und `9cc85cf0`; jede Aussage des Vertrags gefahren
      oder als übernommen gekennzeichnet, §7.

Gate- und Closure-Pflichten (zählen nicht zu den Liefer-Punkten):

- [x] `make gates` Exit 0 (Exit-Code direkt ausgewertet,
      [`AGENTS.md`](../../../../AGENTS.md) §3.9). Der Suchlauf nach den bewegten
      Eigenschaften steht in §3. Beleg: §7, Läufe 5, 9, 11 und 13.
- [ ] **Bedingung vor der Closure — Ausgang für**
      `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot` (3×): Die Entscheidung liegt
      beim Nutzer, der Planner trägt sie ein; die Vorlage steht in der `state.md`
      des Eintrags. Kein Liefer-Punkt und keine Bedingung für den Start.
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
| `internal/application/port/logport/log.go` | neu | `LogPort`, `NoopLog` und `noopLog`, unverändert aus `port/outbound/log.go`; dazu ein Paket-Kommentar |
| `internal/application/port/outbound/log.go` | update | nur noch zwei Aliase |
| `internal/adapters/driving/grpc/`: `administration.go`, `server.go`, `errorinfo_test.go`, `server_test.go` | update | Import `outbound` → `logport` |
| `internal/adapters/driving/grpc/administration_test.go` | update | Import `logport` zusätzlich; `outbound` bleibt für die Fehlerwerte |
| `internal/adapters/driving/http/`: `consumer.go`, `diagnose.go`, `errors.go`, `readchanges.go`, `registerconsumer.go`, `retention.go`, `server.go`, `sse.go`, `verwaltung.go`, `errors_test.go` | update | Import `outbound` → `logport` |
| `internal/adapters/driving/replication/receive/receive.go` | update | Import `logport` zusätzlich; `outbound` bleibt für `SchemaStorePort` |
| `internal/adapters/driving/replication/receive/seam_test.go` | update | Import `outbound` → `logport` |
| `.a-check.yml` · `harness/sensors/a-check.md` · `harness/README.md` | update | Texte unten |
| `internal/adapters/driving/http/server.go`, Paket-Kommentar | update (Nachzug des Implementers) | er zitierte den Glob `adapters: ["internal/adapters/**"]` als Schicht dieses Pakets; seine Schicht ist jetzt `driving` |
| `internal/adapters/driving/grpc/administration.go`, `internal/adapters/driving/http/`: `consumer.go`, `registerconsumer.go`, `retention.go`, `server.go`, `verwaltung.go`, nur Kommentare | update (nach dem Review) | sie sagten, der Adapter importiere ausschließlich Inbound Ports; Texte aus der Schlussfassung |

In allen Dateien unter `driving` wird `outbound.LogPort` zu `logport.LogPort` und
`outbound.NoopLog` zu `logport.NoopLog`, auch in Kommentaren.
`port/outbound/log_test.go` bleibt, wo es ist: Es prüft den Alias und über ihn das
neue Paket. `mapper.go` ändert sich nicht.

**Größe:** 19 Go-Dateien, zwei Schichten (Ports, Driving Adapter), drei
Liefer-Punkte. Der Slice bleibt ganz: 17 der 19 Dateien tauschen nur Import und
Paketname, und das Log-Paket allein liefert keine Prüfung.

**Commit-Folge:** erst der Go-Umbau, dann `.a-check.yml` mit Vertrag und Index.
Umgekehrt ist `make a-check` zwischen den Commits rot: die Konfiguration unten
meldet am unveränderten Go-Baum `gesamt: 14 Befund(e)`, je einen in den zehn
HTTP- und vier gRPC-Dateien der Tabelle, die den Import tauschen (vom Planner
gemessen an einer Kopie von `fdd4266c`).

**Texte des Architect** (wörtlich: 1 und 2 aus dem Verdikt
`architect-verdict-adr-0166-umsetzungsvorgabe` §3, 3 bis 5 aus
`architect-verdict-adr-0166-schlussfassung` und dem Nachtrag
`architect-verdict-adr-0168-nachtrag`; weicht etwas ab, gilt das jüngere Verdikt).

1. `internal/application/port/outbound/log.go`, vollständig:

```go
package outbound

import "github.com/pt9912/pg-change-feed/internal/application/port/logport"

// LogPort und NoopLog sind Aliase auf `logport`: Driving Adapter importieren
// jenes Paket, Driven Adapter, Use Cases und Bootstrap dieses (`ADR-0166`).
type LogPort = logport.LogPort

var NoopLog = logport.NoopLog
```

2. Paket-Kommentar in `logport/log.go`:

```go
// Package logport trägt das Betriebs-Logging als Fähigkeit für beide
// Adapter-Seiten. Es steht neben `port/outbound`, weil Driving Adapter jenes
// Paket nicht importieren (`ADR-0166`).
package logport
```

3. `.a-check.yml`, vollständig:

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
  # `internal`, `application` und `adapters` fangen jeden Pfad auf, der keine
  # eigene Schicht hat. Sie haben keine Kante: Ein neues Paket, das eine andere
  # Schicht benutzt oder von ihr benutzt wird, bekommt hier zuerst seine Schicht
  # (ADR-0168).
  internal: ["internal/**"]
  application: ["internal/application/**"]
  adapters: ["internal/adapters/**"]
  domain:   ["internal/domain/**"]
  # `ports` trägt jedes Paket unter `port/` außer den Inbound und Outbound
  # Ports: `apiauth`, `apifault` und `logport`.
  ports:    ["internal/application/port/**"]
  inbound:  ["internal/application/port/inbound/**"]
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
  # damit die Adapter, `tooling` und `examples` ihn referenzieren können, ohne
  # einander zu referenzieren.
  contract: ["gen/**"]
edges:
  # Abhängigkeiten zeigen nach innen (ADR-0002): Ports und Use Cases
  # referenzieren die Domain; Adapter referenzieren Ports und Domain-Typen
  # (Mapper übersetzen) — nicht umgekehrt.
  - {from: ports,    to: domain}
  - {from: inbound,  to: domain}
  - {from: outbound, to: domain}
  # `apifault` klassifiziert Fehlerwerte der Inbound und Outbound Ports;
  # `outbound` führt `LogPort` und `NoopLog` aus `logport` weiter. Zwischen
  # `inbound` und `outbound` gibt es keine Kante.
  - {from: ports,    to: inbound}
  - {from: ports,    to: outbound}
  - {from: outbound, to: ports}
  - {from: app,      to: domain}
  - {from: app,      to: ports}
  - {from: app,      to: inbound}
  - {from: app,      to: outbound}
  # Die Kante `driving` → `outbound` gibt es nicht: Ein Driving Adapter spricht
  # über Inbound Ports. `stream` → `outbound` gilt für das ganze Paket, erlaubt
  # ist dort nur `SchemaStorePort` samt seinen Fehlerwerten (ADR-0166).
  - {from: driving,  to: ports}
  - {from: driving,  to: inbound}
  - {from: driving,  to: domain}
  - {from: stream,   to: ports}
  - {from: stream,   to: inbound}
  - {from: stream,   to: outbound}
  - {from: stream,   to: domain}
  # `driven` → `inbound` braucht nur ein Test von `postgresstorage` für einen
  # Fehlerwert; im übrigen Code ist der Import Review-Prüfpflicht.
  - {from: driven,   to: ports}
  - {from: driven,   to: inbound}
  - {from: driven,   to: outbound}
  - {from: driven,   to: domain}
  # Die erzeugte Vertragsfläche steht den Adaptern, den Wegwerf-Clients und den
  # Beispielen offen. `tooling` und `examples` haben keine Kante auf eine
  # Schicht unter `internal/**`; ein solcher Import bleibt `wrong-direction`.
  - {from: driving,  to: contract}
  - {from: stream,   to: contract}
  - {from: driven,   to: contract}
  - {from: tooling,  to: contract}
  - {from: examples, to: contract}

# Wanduhr (`ADR-0165`): Ports und Use Cases lesen die Zeit über den
# `ClockPort`, die Domain importiert `time` nicht. Die Muster sind Text: ein
# Alias-Import (`import t "time"`) in Ports oder Use Cases bleibt ungemeldet.
# `application`, `inbound` und `outbound` sind eigene Schichten und brauchen
# deshalb je eine eigene Zeile.
forbidden_constructs:
  domain: ['"time"']
  ports: ["time.Now", "time.Since", "time.Until"]
  inbound: ["time.Now", "time.Since", "time.Until"]
  outbound: ["time.Now", "time.Since", "time.Until"]
  app: ["time.Now", "time.Since", "time.Until"]
  application: ["time.Now", "time.Since", "time.Until"]

# Composition Root (`ADR-0026`): die Verdrahtung konkreter Adapter lebt in
# `internal/bootstrap` und `cmd` — und in den Verdrahtungs-Tests, die
# denselben Aufbau als Test tragen (MVP-Integrationstest gegen die
# Compose-Umgebung, `test/integration`).
composition_root:
  - "internal/bootstrap/**"
  - "cmd/**"
  - "test/integration/**"
  # Die vier Testdateien verdrahten nichts: Sie geben Fehlerwerte der Outbound
  # Ports in ihre Fakes und sind hier von allen Schichten-Regeln ausgenommen
  # (ADR-0166).
  - "internal/adapters/driving/grpc/administration_test.go"
  - "internal/adapters/driving/http/diagnose_test.go"
  - "internal/adapters/driving/http/errorcode_test.go"
  - "internal/adapters/driving/http/readchanges_test.go"
markers:
  ignore_symbols: []
```

   Die Adapter-Schichten bekommen **kein** `role: adapter`: a-check meldet sonst die
   Importe zwischen `decode`, `mapper` und `receive` (12 Befunde, übernommen aus dem
   Verdikt).

4. `harness/sensors/a-check.md` §Vertrag, der Teil ab „Abhängigkeiten zeigen nach
   innen“, wird ersetzt durch:

```text
Abhängigkeiten zeigen nach innen, Driving und Driven Adapter importieren
einander nicht, und Driving Adapter importieren keine Outbound Ports; allein der
Replication Stream darf es (`wrong-direction`, `ADR-0166`).
Inbound und Outbound Ports importieren einander nicht. Ein Paket unter
`internal/` ohne eigene Schicht darf keine der übrigen Schichten importieren und
von keiner importiert werden (`wrong-direction`; bei Paketen direkt unter
`internal/adapters/` je nach Importeur auch `app-impurity`, `port-impurity` oder
`lateral-adapter`; `ADR-0167`).
Domain, Ports, Use Cases und jedes weitere Paket unter `internal/application/`
lesen die Wanduhr nicht direkt
(`forbidden-construct`, in der Schicht `ports` `port-impurity`; `ADR-0165`,
`ADR-0168`).
Dateien unter `composition_root` sind von diesen Regeln ausgenommen, darunter
vier einzeln genannte Tests der HTTP- und gRPC-Adapter.
```

   §Grenze Punkt 3 wird ersetzt durch:

```text
3. **Import-Ebene und Text, nur Go** — einen Import beurteilt der Lauf nur nach
   den Schichten von Quelle und Ziel. Aus jeder Schicht bleibt deshalb
   ungemeldet:
   - ein Import, dessen Ziel in keiner Schicht liegt: Fremdmodule (etwa `pgx`),
     die Standardbibliothek und Pakete außerhalb der `layers`-Globs, etwa unter
     `cmd/` oder `test/integration/`. Nur `time` in der Domain meldet das
     Wanduhr-Verbot;
   - ein Import innerhalb derselben Schicht, etwa `http` nach `grpc`, zwischen
     zwei Driven Adaptern oder `internal/util` nach `internal/bootstrap`. Nur in
     der Auffangschicht `adapters` ist er ein Befund, wenn Quelle und Ziel nicht
     im selben Verzeichnis direkt unter `internal/adapters/` liegen;
   - ein Import, den eine Kante erlaubt, obwohl die Regel enger ist: ein Driven
     Adapter auf einen Inbound Port, der Replication Stream auf einen anderen
     Outbound Port als `SchemaStorePort`;
   - was ein erlaubtes Paket aus einer nicht erlaubten Schicht weiterreicht, etwa
     `apifault` einen Outbound Port per Alias an einen Driving Adapter;
   - ein Import in unüblicher Schreibweise, etwa als Rohstring oder hinter `;`.

   Das Wanduhr-Verbot sucht die Muster aus `.a-check.yml` als Text je Zeile, ohne
   Kommentare; Importe und Symbole kennt es nicht. Überall, wo es gilt, bleibt
   deshalb jede Schreibweise ungemeldet, in der das Muster nicht zusammenhängend
   dasteht: in der Domain, wo es der Import `"time"` ist, etwa ein Rohstring;
   sonst etwa ein Alias, ein Punkt-Import oder ein Umbruch nach `time.`.
   Umgekehrt wird jeder Text gemeldet, der das Muster enthält, etwa ein
   Zeichenketten-Literal oder außerhalb der Domain `uptime.Now`. Was dieser Punkt
   als ungemeldet nennt, bleibt Review-Prüfpflicht.
```

   §Bindung nennt zusätzlich `ADR-0166`, `ADR-0167` und `ADR-0168` als Links; im Text des
   Vertrags werden die ADR-Kennungen verlinkt.

5. `harness/README.md` §Sensors, Zeile `make a-check`: Der Vertrag bleibt, wie
   `slice-acheck-wanduhr-verbot` ihn setzt. Die Bindung nennt zusätzlich:

```text
[`ADR-0166`](../docs/plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
[`ADR-0167`](../docs/plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md)
[`ADR-0168`](../docs/plan/adr/0168-auffangschicht-application-und-import-saetze-der-api-adapter.md)
```

- **Suchlauf** ([`AGENTS.md`](../../../../AGENTS.md) §3.13), gemessen am Parent
  `fdd4266c`; die bewegten Eigenschaften nennt das Verdikt §4 (`adapters → ports`,
  `lateral-adapter`, `app-impurity`, `outbound.LogPort`, `outbound.NoopLog`):

```suchlauf
fdd4266c 5 -n -E 'from: adapters|`adapters` →' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
fdd4266c 21 -n -E 'lateral-adapter|app-impurity|port-impurity' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
fdd4266c 178 -n -E 'outbound\.(LogPort|NoopLog)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
fdd4266c 66 -n -E 'outbound\.(LogPort|NoopLog)' -- internal/adapters/driving
fdd4266c 22 -n -E 'application/port/outbound"' -- internal/adapters/driving
```

  Außerhalb des Go-Codes stehen die Treffer in `.a-check.yml`,
  `harness/sensors/a-check.md`, im Plan `slice-acheck-wanduhr-verbot` und in
  `Accepted` ADRs. Der Implementer misst beim Start am neuen Parent nach und
  ergänzt die `diff`-Zeilen.

  Nachmessung des Implementers am Parent `65ac11a0` und am Arbeitsbaum nach dem
  Umbau; die letzten zwei Muster hat er ergänzt (der zitierte Glob und
  „derselben Seite“ aus dem alten Vertrag; der neue Import):

```suchlauf
65ac11a0 5 -n -E 'from: adapters|`adapters` →' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 1 -n -E 'from: adapters|`adapters` →' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 11 -n -E 'lateral-adapter|app-impurity|port-impurity' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 10 -n -E 'lateral-adapter|app-impurity|port-impurity' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 178 -n -E 'outbound\.(LogPort|NoopLog)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 112 -n -E 'outbound\.(LogPort|NoopLog)' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 66 -n -E 'outbound\.(LogPort|NoopLog)' -- internal/adapters/driving
diff 0 -n -E 'outbound\.(LogPort|NoopLog)' -- internal/adapters/driving
65ac11a0 22 -n -E 'application/port/outbound"' -- internal/adapters/driving
diff 7 -n -E 'application/port/outbound"' -- internal/adapters/driving
65ac11a0 14 -n -E 'adapters: +\["internal/adapters|Adaptern? derselben Seite' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 12 -n -E 'adapters: +\["internal/adapters|Adaptern? derselben Seite' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 0 -n -E 'application/port/logport"' -- internal
diff 18 -n -E 'application/port/logport"' -- internal
65ac11a0 13 -n -E 'importiert ausschließlich' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 7 -n -E 'importiert ausschließlich' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 1 -n -E 'Use Cases lesen die Wanduhr|Cases lesen die Wanduhr' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'Use Cases lesen die Wanduhr|Cases lesen die Wanduhr' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
65ac11a0 1 -n -E 'nicht gemeldet werden: ein Import' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
diff 0 -n -E 'nicht gemeldet werden: ein Import' -- . ':!docs/reviews' ':!docs/plan/planning/done' ':!docs/plan/planning/observations' ':!.harness/baseline'
```

  **Gefunden und nachgezogen:** `.a-check.yml`, `harness/sensors/a-check.md` und
  der Paket-Kommentar von `driving/http/server.go`, den die Muster des Verdikts
  nicht treffen; nach dem Review die sechs Kommentare mit „importiert
  ausschließlich“ in den HTTP- und gRPC-Adaptern sowie der Satz zur Wanduhr
  und §Grenze Punkt 3 im Vertrag. **Rest, bleibt stehen:** im ersten, zweiten, sechsten und achten Muster nur `Accepted` ADRs, die
  Vertragszeilen in `harness/sensors/a-check.md` und der Glob der Auffangschicht
  `adapters` in `.a-check.yml`; die 112 Treffer
  sind Go-Code außerhalb von `driving`, der den Alias benutzt; die sieben Importe
  sind `mapper.go`, `receive.go`, `mapper_test.go` und die vier Tests aus
  `composition_root`. **Nichts gefunden** im Suchraum ohne ADRs: ein Zählwort für
  Schichten oder Gruppen außerhalb von `.a-check.yml`, eine Aussage über den
  Outbound-Import der Driving Adapter außerhalb von Vertrag, Konfiguration,
  `spec/architecture.md` und den genannten Kommentaren.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-acheck-wanduhr-verbot` liegt in `done/`
(beide ändern `.a-check.yml` und den Vertrag, die Texte in §3 enthalten seinen
Stand), und `in-progress/` trägt keinen Slice (WIP-Limit 1). Vorgesehen ist er
direkt danach, vor `slice-gate-werkzeug-dcheck-v0-94-0` und vor
`slice-spec-festlegungen-code-gates`.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): der Umbau verlangt eine
  Änderung an Driven Adaptern, Use Cases, Bootstrap oder `mapper.go`, oder mehr
  als den Tausch von Import und Paketname. Schnitt dann: das Log-Paket samt
  Umstellung der Driving Adapter zuerst, Konfiguration und Vertrag danach.
- `in-progress` → `open` (blockiert — Carveout?): eine Probe widerspricht einem
  Text des Architect. Der Text wird nicht selbst umformuliert, die Frage geht an
  den Architect ([`AGENTS.md`](../../../../AGENTS.md) §3.5). Kein Carveout, das
  Gate bleibt am alten Stand grün.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD aus §2 ist vollständig, `make gates` endet am Stand der Closure mit
Exit 0, die Post-Push-Läufe `ci` und `e2e` (PostgreSQL 17 und 18) am gepushten
Stand des Umbaus sind gelesen und grün, und §7 trägt einen Lerneintrag.
`examples` trägt nichts bei: kein Client importiert `internal/**`.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Das neue Paket hat keine eigene Testdatei.** `make coverage-gate` lief in der
  Probe des Architect nicht. Erwartet ist kein Verlust, weil `-coverpkg` paketübergreifend
  misst (`Dockerfile`, Stufe `coverage`) und `port/outbound/log_test.go` den Code über den Alias ausführt; zu
  belegen durch `make gates`. — **Ausgang:** offen bis Closure.
- **Die Konfiguration verliert eine Prüfung, die niemand geprobt hat.** Der
  Architect hat 36 Mutationen vor und nach der Trennung verglichen, andere
  Importpaare sind aus den Kanten hergeleitet. — **Ausgang:** offen bis Closure.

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

**Belege des Implementers** (2026-12-24, alle gemessen; Commits `5c4ede17`
Go-Umbau, `512db5e1` Konfiguration, Vertrag, Index, und nach dem Review `d7bc6495`
Schlussfassung von Konfiguration, Vertrag, Index und Kommentaren, `66d02a8a`
Wanduhr-Verbot in ganz `internal/application` und `9cc85cf0` Vertrag und Verweise auf
`ADR-0168`). Die DB-Tests aus Lauf 3 sind danach nicht wiederholt: `d7bc6495` ändert
in Go nur Kommentare, die zwei späteren Commits kein Go.

| # | Befehl | Exit | Gedruckte Zeile |
|---|---|---|---|
| 1 | `make test` am Stand `5c4ede17` | 0 | kein `FAIL`; `ok … internal/application/port/outbound`, `? … internal/application/port/logport [no test files]` |
| 2 | `make fmt-check` | 0 | `fmt-check: 359 Go-Dateien geprüft, alle formatiert` |
| 3 | `make test-replication`, danach `make test-store` (PostgreSQL 18.7), begonnen am Stand `5c4ede17` | 0 / 0 | beide: `db-coverage: OK — DB-Adapter-Coverage 82.70% erfuellt Schwelle 80%` |
| 4 | `make a-check`, mit alter Konfiguration nach dem Go-Umbau und mit neuer Konfiguration | 0 / 0 | je `gesamt: 0 Befund(e)` |
| 5 | `make gates` am Stand `512db5e1` mit dieser Plan-Datei im Arbeitsbaum | 0 | `coverage-gate: OK — Coverage 84.20% erfüllt Schwelle 80%` |
| 6 | `make test` am Inhalt von `d7bc6495` | 0 | kein `FAIL` |
| 7 | `make fmt-check`, `make kommentar-kennungen DIFF=65ac11a0`, ebenda | 0 / 0 | `fmt-check: 359 Go-Dateien geprüft, alle formatiert`; kein Kandidat |
| 8 | `make a-check`, ebenda | 0 | `gesamt: 0 Befund(e)` |
| 9 | `make gates` am Stand `d7bc6495` mit dieser Plan-Datei im Arbeitsbaum | 0 | `coverage-gate: OK — Coverage 84.20% erfüllt Schwelle 80%` |
| 10 | `make a-check` am Inhalt von `66d02a8a` | 0 | `gesamt: 0 Befund(e)` |
| 11 | `make gates` am Stand `66d02a8a` mit dieser Plan-Datei im Arbeitsbaum | 0 | `coverage-gate: OK — Coverage 84.20% erfüllt Schwelle 80%` |
| 12 | `make a-check` am Inhalt von `9cc85cf0` | 0 | `gesamt: 0 Befund(e)` |
| 13 | `make gates` am Stand `9cc85cf0` mit dieser Plan-Datei im Arbeitsbaum | 0 | `coverage-gate: OK — Coverage 84.20% erfüllt Schwelle 80%` |

Coverage am Parent `65ac11a0` (`make coverage-gate` auf einem Klon, Exit 0): auch
84.20%.

**Mutationen** auf einer Kopie im Scratchpad: je eine zusätzliche Go-Datei
`zz_probe.go`, a-check v0.26.0 (`dee4e097…`) direkt als Container aufgerufen, mit der
Konfiguration aus `66d02a8a` (`9cc85cf0` ändert darin nur eine Kennung im Kommentar).
Die drei aus §2:

| Mutation | Exit | Gedruckte Zeile (Importpfad gekürzt) |
|---|---|---|
| Import von `port/outbound` in `driving/http` | 1 | `internal/adapters/driving/http/zz_probe.go:3: wrong-direction: driving -> outbound (…/port/outbound)` |
| Import von `port/outbound` in `driving/grpc` | 1 | `internal/adapters/driving/grpc/zz_probe.go:3: wrong-direction: driving -> outbound (…/port/outbound)` |
| `time.Now()` in `port/outbound` | 1 | `internal/application/port/outbound/zz_probe.go:5: forbidden-construct: verbotenes Konstrukt: time.Now` |

**Aussagen des Vertrags**, dieselbe Kopie; jede Erwartung traf ein:

- **Richtung, je Exit 1 und `wrong-direction`:** Domain → Inbound und Outbound
  Ports; `port/inbound` → Use Case; `port/outbound` → Use Case und Driven Adapter;
  Use Case → Driving und Driven Adapter; `driving/http` → Use Case und Driven
  Adapter; `replication/receive` → Driven Adapter; Driven Adapter → `driving/http`
  und `replication/receive`. Grün: `port/outbound` in `receive` und `mapper`.
- **Inbound und Outbound Ports:** jede der beiden Richtungen Exit 1; ein Alias auf
  `SchemaStorePort` in `port/inbound` Exit 1, in `apifault`, `apiauth` und
  `logport` Exit 0, auch bei Benutzung aus `driving/http`.
- **Paket ohne eigene Schicht, je Exit 1:** `internal/util` aus Domain, den drei
  Port-Schichten, Use Case, `driving/http` und `receive` (`wrong-direction`);
  `internal/adapters/pgutil` aus denselben und aus `natsstream` (Use Case
  `app-impurity`, `port/logport` `port-impurity`, sonst `wrong-direction`);
  `internal/bootstrap` aus fünf Schichten; `pgutil` → Domain, `port/outbound`,
  Use Case und Driven Adapter; `util` → Domain; `pgutil` → zweites Paket unter
  `internal/adapters/` (`lateral-adapter`); `util` → `pgutil`
  (`wrong-direction`); `internal/application/helper` → `pgutil` (`app-impurity`);
  `pgutil` → `util` und → `internal/bootstrap`; `helper` → `util` und →
  `internal/bootstrap`; `util` → `helper`. Exit 0: `util` → `internal/bootstrap`;
  `helper` → zweites Paket direkt unter `internal/application/`.
- **Vertragsfläche `gen/cdc/stream/v1`:** Exit 0 aus `driving/http`, `driving/grpc`,
  `receive` und `natsstream`; Exit 1 aus dem Use Case.
- **Wanduhr, je Exit 1:** `time.Now()` in `port/logport` (`port-impurity`), in
  `port/inbound`, in `usecase/capture` und der Import von `time` in
  `domain/model` (`forbidden-construct`); `time.Now()`, `time.Since` und
  `time.Until` in `internal/application/helper` (`forbidden-construct`), dagegen
  `time.Now()` in `internal/util` Exit 0; das Literal `"time.Now"` und
  `uptime.Now()` in `port/inbound`, `port/outbound`, `usecase/capture`.
- **`composition_root`:** ohne den Eintrag je einer der vier Testdateien 1 Befund,
  Exit 1; `internal/bootstrap` mit Adaptern beider Seiten Exit 0.
- **Grenze, je Exit 0:** `pgx` in Domain, beiden Port-Paketen und Use Case; `http` →
  `grpc`; `natsstream` → `natsnotify` und → `port/inbound`; `ChangeStorePort` in
  `receive`; ein Paket unter `cmd/` und `test/integration` aus Domain, Use Case,
  `port/inbound`, `port/outbound`, `driving/http`, `natsstream`, `internal/util` und
  `internal/application/helper`; `port/outbound` in `driving/http` als Rohstring und hinter `;`;
  `time` als Rohstring in der Domain; Alias, Punkt-Import, Umbruch nach `time.` und
  `time.Now()` im Kommentar in `port/inbound`, `port/outbound`, `usecase/capture`.
- **Neue Fassung von §Grenze Punkt 3, selbst gefahren:** Exit 0 für `pgutil` ↔
  `pgutil/sub`; für `pgx` und `net/http` in `application/helper`, `pgutil`,
  `internal/util`, `driving/http`, `natsstream`, `receive` und `domain/model`; in
  `application/helper` für Alias, Punkt-Import, Umbruch und Kommentar mit
  `time.Now` sowie für `pgutil` als Rohstring und hinter `;`; für `uptime.Now()` in
  der Domain. Exit 1 für `pgutil/sub` → `zweites`, `pgutil` → `zweites/sub` und
  `internal/adapters` ↔ `pgutil` (`lateral-adapter`); für das Literal `"time.Now"`
  und `uptime.Now()` in `application/helper` und den Alias-Import von `time` in der
  Domain (`forbidden-construct`).
- **Übernommen** aus `architect-verdict-adr-0168-nachtrag` §4, nicht selbst gefahren:
  dass die Grenzen in den Schichten gelten, die hier nicht genannt sind (Ziel ohne
  Schicht aus allen 14, Import innerhalb der Schicht in den 13 außer `adapters`,
  unübliche Schreibweise aus sieben).
- **Commit-Folge:** die Konfiguration aus `66d02a8a` am Go-Baum von `65ac11a0`
  meldet `gesamt: 14 Befund(e)`, wie §3 es nennt.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Stand `3af89d3b`
nach a-check, Port, Adapter und Vertrag durchgesehen; Zähler ist die Zahl der
Dateien unter `evidence/`:

- [`BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open`](../observations/BEO-PGC/messwerkzeug-grenze-unbenannt-fail-open/observation.md)
  — 4×, verkörpert in [`AGENTS.md`](../../../../AGENTS.md) §4: Jede geänderte
  Zusage oder Grenze des Vertrags ist an einem Fall gefahren; die Fälle nennt das
  Verdikt §5.
- [`BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger`](../observations/BEO-PGC/gate-scope-erweiterung-ohne-adr-traeger/observation.md)
  — 3×, verkörpert; die neuen Schichten und Ausnahmen trägt
  [`ADR-0166`](../../adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md).
- [`BEO-PGC/regel-weiter-als-ihr-sensor`](../observations/BEO-PGC/regel-weiter-als-ihr-sensor/observation.md)
  — 4×, teilweise verkörpert; die Kante des Streams gilt für ganz `port/outbound`,
  der Vertrag nennt das als Grenze.
- [`BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot`](../observations/BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot/observation.md)
  — 3×, Schwelle erreicht, offen; berührt den Gegenstand nicht, den Ausgang trägt
  die Bedingung in §2.

**Modus-Begründungsblock:** entfällt — alle berührten Sub-Areas GF.
