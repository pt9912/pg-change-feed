# Review-Report: slice-driving-adapter-outbound-trennung — 2026-12-24

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier). Dazu Design: [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) und die Ergänzung der Architektur-Sicht, beide bisher ohne Review.

**Gegenstand:** Diff `65ac11a0..36640355` (3 Commits, nicht gepusht): `5c4ede17` (Go-Umbau), `512db5e1` (Konfiguration, Vertrag, Index), `36640355` (Belege im Plan); zusätzlich `863c3324` (ADR, Index, `spec/architecture.md`; auf `origin/main`)

**Skill:** `.harness/skills/reviewer.md` @ 36640355
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-24

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext:**

- Slice-Plan `slice-driving-adapter-outbound-trennung` (Stand `36640355`)
- [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md), [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md), [`ADR-0076`](../plan/adr/0076-beispiel-clients-examples-oeffentlicher-draht-vertrag.md), [`ADR-0042`](../plan/adr/0042-transport-typen-am-port.md), [`ADR-0041`](../plan/adr/0041-a-check-maschinenform-architekturpruefung.md)
- Verdikte `architect-verdict-adr-0166-umsetzungsvorgabe`, `architect-verdict-driving-adapter-outbound-ports`
- [`AGENTS.md`](../../AGENTS.md) §3, §4; [`spec/architecture.md`](../../spec/architecture.md) §2, §4
- voriger Report am gleichen Modul: `review-slice-acheck-wanduhr-verbot`
- Keine `LH-*`-ID berührt

## Eigene Messungen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort (`--network none`, read-only), auf Kopien im Scratchpad aus `git archive 36640355`. „Alt“ ist die `.a-check.yml` aus `65ac11a0` auf demselben Baum. Exit-Codes direkt gelesen.

**Vergleich alt gegen neu.** Je eine eingebaute Go-Datei für jedes Paar aus 20 Quell-Verzeichnissen und 23 Import-Zielen, dazu je `pgx`, `net/http` und die drei Wanduhr-Aufrufe. Alte Konfiguration: 287 Befunde, neue: 286.

- **Alt rot, neu grün:** nur Importe eines Pakets, das unter `internal/adapters/` liegt, aber weder unter `driving/` noch unter `driven/` (siehe F-1). Kein weiteres Paar verliert seinen Befund.
- **Alt grün, neu rot:** `driving` → `port/outbound`; `driving` ↔ `replication`; Driven Adapter und `replication` → `gen/**` (siehe F-3); ein Paket ohne Schicht → Domain, Ports, `gen/**`.

| Lauf | Ergebnis |
|---|---|
| Bestand mit neuer und mit alter Konfiguration | je `gesamt: 0 Befund(e)`, Exit 0 |
| neue Konfiguration am Go-Baum von `65ac11a0` | 14 Befunde, Exit 1, wie im Plan |
| neues Paket `internal/adapters/pgutil` (importiert `pgx`), importiert aus `usecase/capture`, `domain/model`, `driving/http` | alt je 1 Befund, Exit 1; neu je 0 Befunde, Exit 0, mit Abdeckungs-Hinweis |
| Bestand ohne Kante `stream` → `outbound` | **3** Befunde: `mapper.go`, `mapper_test.go`, `receive.go` |
| dasselbe am Go-Baum vor dem Umbau | 4 Befunde im Stream (dazu `seam_test.go`) |
| Schicht `outbound` vor `ports` und `stream` vor `driving` geschrieben | derselbe `wrong-direction`; die Reihenfolge ist egal, der längste Präfix zählt |
| `role: adapter` an den drei Adapter-Schichten | 12 Befunde |
| `time.Now` in `port/outbound` ohne die Zeile `outbound` | 0 Befunde |
| je einer der vier Testdateien ohne Eintrag in `composition_root` | je 1 Befund, Exit 1 |
| Driven Adapter importiert in jeder der vier Testdateien | je 0 Befunde, Exit 0 |
| `port/outbound` in vier Nachbarn der Einträge (`http/administration_test.go`, `grpc/readchanges_test.go`, `http/sub/diagnose_test.go`, `http/diagnose_test2.go`) | 4 Befunde, Exit 1: die Einträge gelten nur für die genannte Datei |
| `type Store = outbound.SchemaStorePort` in `port/inbound`, benutzt in `driving/http` | 0 Befunde, Exit 0 (siehe F-4) |

**Weitere Läufe:** `make gates` am Stand `36640355` Exit 0 · `make suchlauf-nachmessen`: `19 Zeilen stimmen` · `make fmt-check`: `359 Go-Dateien geprüft, alle formatiert` · `make kommentar-kennungen DIFF=65ac11a0`: ein Kandidat (F-5) · `.a-check.yml` ist gleich dem Block im Verdikt (`diff` ohne Ausgabe).

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die alte Schicht galt für `internal/adapters/**`, die neuen Globs decken nur `driving/**` und `driven/**`. Ein Paket daneben, etwa ein Hilfspaket `internal/adapters/pgutil` mit `pgx`, darf jetzt aus Use Case, Domain und Driving Adapter importiert werden: Exit 0 mit Hinweis, vorher Exit 1. Heute gibt es kein solches Paket. Die ADR nennt den Verlust nicht; ihre Zeile „kein Verlust“ leitet die nicht gemessenen Paare aus den Kanten her, und das stimmt hier nicht. | `AGENTS.md` §3.6; [`ADR-0166`](../plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) §Fitness Function; `ARC-002` | `.a-check.yml:23` · `driven:   ["internal/adapters/driven/**"]` | ja — `make a-check` mit alter und neuer Konfiguration auf der Probe | Schichten-Trennung verliert Prüfung |
| F-2 | LOW | Die ADR nennt „vier Befunde im Bestand“ ohne die Kante `stream` → `outbound` und als Messgrundlage eine Kopie mit dem Go-Umbau. Dort sind es drei; vier ergeben sich nur ohne den Umbau. Das Verdikt trägt dieselbe Zahl. Nach dem Skill eine HIGH-Klasse; LOW, weil an der Zahl keine Entscheidung hängt und kein Versagen folgt. | `AGENTS.md` §3.12 Instanz A | `docs/plan/adr/0166-…-replication-stream.md:116` · „vier Befunde im Bestand“; Verdikt zur Umsetzung §5 | nein — Nachmessen | Zahl im Träger driftet gegen die Messung |
| F-3 | LOW | `replication` und Driven Adapter dürfen `gen/**` nicht mehr importieren (`wrong-direction`, vorher erlaubt). Die ADR erlaubt `gen/**` in Entscheidung 1 jedem Driving Adapter, und [`ADR-0076`](../plan/adr/0076-beispiel-clients-examples-oeffentlicher-draht-vertrag.md) führt die Kante für alle Adapter. Weder ADR noch Vertrag nennen die Verschärfung. Sie ist laut und trifft im Bestand niemanden. | `ADR-0166` Entscheidung 1; `ADR-0076` §Fitness Function | `.a-check.yml:81` · `{from: driving,  to: contract}` | ja — `make a-check` auf der Probe | Konfiguration enger als die Entscheidung |
| F-4 | LOW | Ein Import zwischen `port/inbound` und `port/outbound` bleibt in beide Richtungen ungemeldet. Damit erreicht ein HTTP-Endpunkt `SchemaStorePort` über einen Alias im Inbound Port, Exit 0. Vor dem Slice war das ebenso; neu ist die Zusage, dass Driving Adapter keine Outbound Ports importieren. §Grenze Punkt 3 nennt die Form nicht. | `AGENTS.md` §4, zweite Regel | `harness/sensors/a-check.md:30` · „**Import-Ebene und Text, nur Go**“ | nein — Nachfahren der Probe | Messwerkzeug-Grenze unbenannt |
| F-5 | LOW | Der Kommentar über `composition_root` trägt zwei Kennungen. Bekannt, liegt beim Architect. | `AGENTS.md` §3.7 | `.a-check.yml:95` · „Composition Root (`ADR-0026`)“ | ja — `make kommentar-kennungen` | Herkunft als Kette |
| F-6 | LOW | Beide Kopfkommentare sagen, der Adapter importiere „ausschließlich“ Inbound Ports und Domain-Typen; er importiert auch `logport`, `apiauth` oder `apifault` und (gRPC) `gen/**`. Die Fassung in `server.go` hat dieser Diff geändert. Bekannt, liegt beim Architect. | `ADR-0166` Entscheidung 1; `AGENTS.md` §3.7 | `internal/adapters/driving/http/server.go:3`, `internal/adapters/driving/grpc/administration.go:5` · „importiert ausschließlich Inbound Ports“ | nein | Kommentar ungenau zur Regel |
| F-7 | INFO | Der neue Absatz der Sicht nennt nur den Fall „geänderte Tabellenform“. `observeRelation` liest bei jeder Relation einer aktivierten Tabelle, registriert auch eine fehlende Spaltenform ohne Änderung und registriert bei einer unzulässigen Änderung nichts. Außerdem fehlt `gen/**` in der Zeile Driving, das die ADR erlaubt. | `AGENTS.md` §3.12 Instanz B | `spec/architecture.md:81` · „Erhält der Stream eine geänderte“ | nein | Sicht ungenau zum Code |
| F-8 | INFO | `NoopLog` heißt in Kommentar und ADR „Alias“, ist in Go aber eine zweite Variable mit demselben Wert. Eine Zuweisung an eine der beiden ließe die andere stehen. Im Bestand weist niemand zu. | Maintainability | `internal/application/port/outbound/log.go:9` · `var NoopLog = logport.NoopLog` | nein | Alias-Begriff ungenau |
| F-9 | INFO | Unter den vier Optionen der ADR fehlt „nichts tun“; Option A ändert schon den Wortlaut. Die Mindestzahl von drei ist erfüllt. | Hausform der ADRs, etwa `ADR-0042` §Verglichene Alternativen | `docs/plan/adr/0166-…-replication-stream.md` · „A — nur den Wortlaut an den Bestand anpassen“ | nein | ADR ohne Null-Option |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Go-Umbau, Verhalten | geprüft, ohne Befund außer F-8 — normalisiert man den Paketnamen, bleiben in `internal/adapters` nur Importzeilen und der Kopfkommentar in `server.go` übrig; der Code in `logport/log.go` ist gleich dem alten in `port/outbound/log.go`. `LogPort` ist ein Typ-Alias, also derselbe Typ für Driven Adapter und Bootstrap |
| Reste und Umfang | geprüft, ohne Befund — unter `driving` kein `outbound.LogPort` oder `outbound.NoopLog` mehr; `port/outbound` importieren nur `mapper.go`, `receive.go`, `mapper_test.go` und die vier Testdateien. Driven Adapter, Use Cases und Bootstrap sind nicht im Diff |
| `composition_root`, vier Testdateien | geprüft, ohne Befund — alle vier sind nötig, jeder Eintrag gilt für genau eine Datei. Die Freistellung von allen Regeln nennen ADR, Vertrag und Konfiguration |
| `.a-check.yml` | geprüft, ohne Befund außer F-1, F-3, F-5 — die Aussage zum längsten Präfix hält |
| `harness/sensors/a-check.md` | geprüft, ohne Befund außer F-4 — §Vertrag und die geänderten Teile von §Grenze Punkt 3 halten in der Matrix; `driving` → `replication` wird gemeldet, passend zu „derselben Schicht“ |
| `harness/README.md`, ADR-Index | geprüft, ohne Befund — Bindung und Teilablösungen stimmen |
| `ADR-0166` gegen §3.5 | geprüft, ohne Befund — `863c3324` ändert keine andere ADR, beide `Supersedes` zitieren vorhandenen Text und grenzen ihn ein; die ADR ist seither unverändert |
| `ADR-0166` gegen §3.12 | geprüft, ohne Befund außer F-1, F-2 — nachgemessen: 13 von 19 Dateien, 12 mit Logging, zwei mit `SchemaStorePort`, 12 Falschbefunde, Wanduhr mit und ohne eigene Zeile. Die 36 Mutationen des Architect nicht einzeln wiederholt |
| `spec/architecture.md` gegen §3.4 | geprüft, ohne Befund außer F-7 — keine ADR, kein Slice, keine Welle, kein Datum im neuen Text |
| Slice-Plan §3, §7 | geprüft, ohne Befund — Mutationen, 14 Befunde und Suchlauf bestätigt; der Nachzug von `server.go` ist als eigene Zeile benannt |
| Träger-Nachzug (§3.13) | geprüft, ohne Befund — kein weiterer Träger der alten Schicht `adapters` außer `Accepted` ADRs |
| Commit-Schnitt | geprüft, ohne Befund — je Message eine `ADR-*`-Kennung, keine `SPEC-*`/`ARC-*` im Betreff; Go-Umbau vor Konfiguration, kein `git mv` mit Inhalt gemischt |
| Hard Rules §3.1, §3.2, §3.11 | geprüft, ohne Befund — kein Skript, keine Suppression, kein host-lokaler Pfad |

DB-Tests liefen in diesem Review nicht; die Läufe `make test-store` und `make test-replication` im Plan sind übernommen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Schichten-Trennung verliert Prüfung · Zahl im Träger driftet gegen die Messung · Konfiguration enger als die Entscheidung · Messwerkzeug-Grenze unbenannt · Herkunft als Kette · Kommentar ungenau zur Regel · Sicht ungenau zum Code · Alias-Begriff ungenau · ADR ohne Null-Option

## Verdikt

**Merge-blockierend:** ja, wegen F-1. Der Go-Umbau ändert kein Verhalten, und die neue Regel greift bei HTTP und gRPC. Die Trennung nimmt aber eine Prüfung weg, die `make a-check` vorher hatte, ohne dass eine Entscheidung das nennt.

**Übergabe:** F-1 bis F-7 gehen an den Architect, weil Konfiguration, Vertrag, ADR und Sicht aus seiner Feder stammen; F-1 braucht vor der Closure sein Artefakt. Was daraus an Dateien folgt, setzt der Implementer um. F-8 und F-9 brauchen keine Aktion. Die DoD-Zeile „Review durchgeführt“ bleibt offen, bis F-1 beantwortet ist. DoD und Spec prüft der Verifier.
