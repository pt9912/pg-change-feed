# Architect-Verdikt — Schlussfassung zu `slice-driving-adapter-outbound-trennung`

**Datum:** 2026-12-24 · **Stand:** `a20f18f4` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:**
[Review](review-slice-driving-adapter-outbound-trennung.md), merge-blockierend
wegen F-1.

**Bezug:** [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) ·
[`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md) ·
[`ADR-0076`](../plan/adr/0076-beispiel-clients-examples-oeffentlicher-draht-vertrag.md).

**Geltung:** Die Texte in §2 und §3 ersetzen die Fassungen aus der
[Umsetzungsvorgabe](architect-verdict-adr-0166-umsetzungsvorgabe.md) und gehen
wörtlich an den Implementer. ADR, Index und `spec/architecture.md` liegen im Commit
dieses Verdikts.

## 1. Antwort je Befund

| Befund | Antwort |
|---|---|
| F-1 | Trifft zu, technisch geschlossen: zwei Auffangschichten ohne Kante (`ADR-0167` Entscheidung 1). In der Matrix geht kein Befund mehr verloren |
| F-2 | Trifft zu: drei Befunde. `ADR-0167` berichtigt die Zahl |
| F-3 | Trifft zu: Kanten `stream` → `contract` und `driven` → `contract` ergänzt |
| F-4 | Für Inbound Ports geschlossen: eigene Schicht `inbound`. Der Weg über einen Alias in `apiauth`, `apifault` oder `logport` bleibt offen und steht als Grenze im Vertrag |
| F-5 | Erledigt: zwei Kommentarblöcke, je eine Kennung (§2) |
| F-6 | Erledigt durch die gelieferten Kommentartexte |
| F-7 | Trifft zu: `spec/architecture.md` §2 berichtigt. Die Zeile Driven nennt jetzt auch Domain-Typen und die Vertragsfläche; beides war erlaubt, stand dort aber nicht |
| F-8 | Keine Aktion. `NoopLog` ist eine Variable mit demselben Wert; niemand weist ihr etwas zu. Der Typ `LogPort` ist ein echter Alias |
| F-9 | Keine Aktion. Die geforderten drei Optionen sind da; eine Null-Option änderte die Entscheidung nicht. `ADR-0167` führt eine |

## 2. `.a-check.yml`, vollständig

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
  # `internal` und `adapters` fangen jeden Pfad auf, der keine eigene Schicht
  # hat. Beide haben keine Kante: Ein neues Paket, das eine andere Schicht
  # benutzt oder von ihr benutzt wird, bekommt hier zuerst seine Schicht
  # (ADR-0167).
  internal: ["internal/**"]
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
# `inbound` und `outbound` sind eigene Schichten und brauchen deshalb je eine
# eigene Zeile.
forbidden_constructs:
  domain: ['"time"']
  ports: ["time.Now", "time.Since", "time.Until"]
  inbound: ["time.Now", "time.Since", "time.Until"]
  outbound: ["time.Now", "time.Since", "time.Until"]
  app: ["time.Now", "time.Since", "time.Until"]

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

## 3. Vertrag `harness/sensors/a-check.md`

**§Vertrag**, ganzer Text:

```markdown
Wird dieses Target rot, verletzt der Go-Baum eine der deklarierten
Schichten-Regeln in `.a-check.yml` — die Maschinenform der
Schichten-Constraints aus [`spec/architecture.md` §2](../../spec/architecture.md):
Abhängigkeiten zeigen nach innen, Driving und Driven Adapter importieren
einander nicht, und Driving Adapter importieren keine Outbound Ports; allein der
Replication Stream darf es (`wrong-direction`,
[`ADR-0166`](../../docs/plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)).
Inbound und Outbound Ports importieren einander nicht. Ein Paket unter
`internal/` ohne eigene Schicht darf keine der übrigen Schichten importieren und
von keiner importiert werden (`wrong-direction`; bei Paketen direkt unter
`internal/adapters/` je nach Importeur auch `app-impurity`, `port-impurity` oder
`lateral-adapter`;
[`ADR-0167`](../../docs/plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md)).
Domain, Ports und Use Cases lesen die Wanduhr nicht direkt
(`forbidden-construct`, in der Schicht `ports` `port-impurity`;
[`ADR-0165`](../../docs/plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)).
Dateien unter `composition_root` sind von diesen Regeln ausgenommen, darunter
vier einzeln genannte Tests der HTTP- und gRPC-Adapter.
```

**§Grenze Punkt 3**, nur der erste Satz bis „oder hinter `;`.“ ändert sich; ab „Das
Wanduhr-Verbot sucht“ bleibt der Text:

```markdown
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Schicht (`http` und `grpc`, oder
   zwei Driven Adapter); ein Driven Adapter, der einen Inbound Port importiert;
   ein anderer Outbound Port als `SchemaStorePort` im Replication Stream; ein
   Outbound Port, den ein anderes Paket unter `port/` als `inbound` (etwa
   `apifault`) per Alias an einen Driving Adapter weiterreicht; Importe zwischen
   Paketen unter `internal/`, die beide keine eigene Schicht haben und außerhalb
   von `internal/adapters/` liegen; ein Import einer anderen Schicht in
   unüblicher Schreibweise, etwa als Rohstring oder hinter `;`.
```

„Ein Import von `internal/bootstrap`“ entfällt aus der Liste: Gemeldet wird er
jetzt aus jeder anderen Schicht und aus Paketen unter `internal/adapters/`.
Punkt 1 bleibt. In §Bindung und in der Zeile `make a-check` von
`harness/README.md` kommt `ADR-0167` hinter `ADR-0166`.

**Slice-Plan** (Planner): die dort zitierte Konfiguration und die Vertragstexte auf
diese Fassung ziehen, `ADR-0167` in den Bezug.

## 4. Messungen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort, auf Kopien von
`a20f18f4`; Exit-Codes direkt gelesen. „Alt“ ist `.a-check.yml` aus `65ac11a0`,
„geprüft“ die Fassung im Review, „neu“ die aus §2.

**Matrix:** 957 eingebaute Dateien je Konfiguration. 29 Verzeichnisse importieren je
die 28 anderen, `pgx` und `net/http` und rufen `time.Now`, `time.Since` und
`time.Until` auf. Neun Verzeichnisse haben im Bestand kein Go: `cmd/zzcmd`,
`internal/adapters` selbst, `internal/adapters/pgutil`, `internal/application/helper`,
`internal/util` und je ein neues Paket unter `port/`, `usecase/`, `driving/` und
`driven/`.

| Konfiguration | Dateien mit Befund | alt rot, hier grün |
|---|---|---|
| alt | 447 | — |
| geprüft | 436 | 50, alle mit einem Paket direkt unter `internal/adapters` |
| neu | 558 | **0** |

Alt grün und neu rot sind 111 Dateien: Importe von oder nach Paketen ohne eigene
Schicht einschließlich `internal/bootstrap`, `driving` → `outbound`, `driving` und
`stream` in beide Richtungen, `inbound` → `outbound` und übrige Ports, `outbound` →
`inbound`. `driving`, `stream` und `driven` erreichen `gen/**` ohne Befund.

| Einzelprobe | geprüft | neu |
|---|---|---|
| Bestand | 0 Befunde, Exit 0 | 0 Befunde, Exit 0 |
| `internal/adapters/pgutil` mit `pgx`, importiert in `usecase/capture`, `domain/model`, `driving/http`, `driven/natsstream` | je Exit 0 (alt je Exit 1) | je 1 Befund, Exit 1 |
| Alias auf `SchemaStorePort` in `port/inbound`, benutzt in `driving/http` | Exit 0 | 1 Befund, Exit 1 |
| derselbe Alias in `apifault`, `logport`, `apiauth` | je Exit 0 | je Exit 0 |
| ohne die Kante `stream` → `outbound` | — | 3 Befunde |
| ohne die Zeile `inbound` im Wanduhr-Verbot, `time.Now()` in `port/inbound` | — | Exit 0 |
| ohne die Schicht `adapters`: `internal/util` → `internal/adapters/pgutil` | — | Exit 0; mit ihr Exit 1 |
| je einer der vier Testeinträge entfernt | — | je 1 Befund, Exit 1 |
| ohne die Kante `driven` → `inbound` | — | 1 Befund, `administrationrequest_test.go` in `postgresstorage` |
| `internal/util` → `internal/application/helper`, → `internal/bootstrap` | — | je Exit 0 |
| zwei Pakete direkt unter `internal/adapters` | — | `lateral-adapter` |
| `internal/util`, `internal/application/helper` ↔ `internal/adapters/pgutil` | — | `wrong-direction`, beide Richtungen |

## 5. Nachtrag zum Re-Review (N-1 bis N-3)

**Stand:** `ffa226c0` ·
[Re-Review](review-slice-driving-adapter-outbound-trennung-fixrunde.md). Wo dieser
Nachtrag §2 oder §3 widerspricht, gilt der Nachtrag. Der Wortlaut geht an den
Implementer.

| Befund | Antwort |
|---|---|
| N-1 | Trifft zu, technisch geschlossen: Auffangschicht `application` mit eigener Zeile im Wanduhr-Verbot. Das Verbot auf `internal` zu legen, ginge auch, verböte die Wanduhr aber außerhalb von `internal/application`; `ADR-0165` verlangt das nicht |
| N-2 | Trifft zu, und nicht nur für `ADR-0057`: Derselbe Satz steht in `ADR-0061`, `ADR-0130` und `ADR-0131`. `ADR-0167` löst ihn in allen vieren ab. Die Handler-Kommentare bleiben: Sie verweisen auf die Platzierung des Adapters, und die gilt weiter |
| N-3 | Als Grenze im Vertrag genannt, ein Halbsatz |

### `.a-check.yml`, drei Blöcke

Kommentar und Schichten am Anfang von `layers`:

```yaml
  # `internal`, `application` und `adapters` fangen jeden Pfad auf, der keine
  # eigene Schicht hat. Sie haben keine Kante: Ein neues Paket, das eine andere
  # Schicht benutzt oder von ihr benutzt wird, bekommt hier zuerst seine Schicht
  # (ADR-0167).
  internal: ["internal/**"]
  application: ["internal/application/**"]
  adapters: ["internal/adapters/**"]
```

Die letzten zwei Zeilen des Wanduhr-Kommentars:

```yaml
# `application`, `inbound` und `outbound` sind eigene Schichten und brauchen
# deshalb je eine eigene Zeile.
```

Am Ende von `forbidden_constructs`, nach `app`:

```yaml
  application: ["time.Now", "time.Since", "time.Until"]
```

### `harness/sensors/a-check.md`, zwei Stellen

§Vertrag, der Satz zur Wanduhr:

```markdown
Domain, Ports, Use Cases und jedes weitere Paket unter `internal/application/`
lesen die Wanduhr nicht direkt
(`forbidden-construct`, in der Schicht `ports` `port-impurity`;
[`ADR-0165`](../../docs/plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)).
```

§Grenze Punkt 3: Der Teil „Importe zwischen Paketen unter `internal/`, die beide
keine eigene Schicht haben und außerhalb von `internal/adapters/` liegen;“ wird
ersetzt durch:

```markdown
   Importe zwischen Paketen ohne eigene Schicht, die beide unter
   `internal/application/` liegen oder beide außerhalb von
   `internal/application/` und `internal/adapters/`, etwa `internal/util` nach
   `internal/bootstrap`; ein Import eines Pakets unter `cmd/` oder
   `test/integration/`;
```

Der übrige Text von §Vertrag und §Grenze bleibt.

### Messungen

Pin und Aufruf wie in §4, Kopien von `ffa226c0`. Matrix: 1677 Dateien je
Konfiguration, 39 Verzeichnisse × (38 andere, `pgx`, `net/http`, drei
Wanduhr-Aufrufe).

| Konfiguration | Dateien mit Befund | alt rot, hier grün |
|---|---|---|
| alt (`65ac11a0`) | 789 | — |
| `ffa226c0` | 1066 | 0 |
| neu | 1096 | **0**; auch gegenüber `ffa226c0` 0 |

Neu rot gegenüber `ffa226c0` sind 30 Dateien: neun Wanduhr-Aufrufe in Paketen
direkt unter `internal/application` und 21 Importe zwischen solchen Paketen und
Paketen, die nur in `internal` liegen, einschließlich `internal/bootstrap` als Ziel.

| Einzelprobe, neu | Ergebnis |
|---|---|
| Bestand | `gesamt: 0 Befund(e)`, Exit 0; ohne Hinweis |
| `time.Now()` in `internal/application/helper` | 1 Befund, `forbidden-construct`, Exit 1; mit der Konfiguration aus `ffa226c0` Exit 0 |
| dasselbe ohne die Zeile `application` im Wanduhr-Verbot | Exit 0 |
| `time.Now()` in `internal/util`; 49 Zeilen mit Wanduhr-Aufruf in `internal/bootstrap` | Exit 0, kein Befund |
| `internal/application/helper` → `internal/application/zweites` | Exit 0 |
| `internal/application/helper` → `internal/util`, → `internal/bootstrap` | je `wrong-direction`, Exit 1 |
| Import von `cmd/teil` oder `test/integration` aus jedem der übrigen Verzeichnisse | 76 Dateien, kein Befund |
| die Proben aus §4 (`pgutil`, Alias, Kanten, Testeinträge) | gleiches Ergebnis wie dort; nur `internal/util` → `internal/application/helper` ist jetzt `wrong-direction` |
