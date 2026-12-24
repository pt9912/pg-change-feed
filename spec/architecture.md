# Architektur — PG Change Feed

**Status:** Aktiv. **Letzte Änderung:** 2026-12-24.

**Rolle:** Sicht-Stratum — *keine* eigenen Anforderungen, derivativ. Regeln:
Baseline-Regelwerk `modul-03-spec.md` §Ziel-Form: Architektur-Sicht.

**Hard Rule:** Diese Datei enthält *keine* Wellen, Slices, Commit-Hashes
oder Closure-Daten, **keine ADR-Bezüge** — die Sicht steht im
Stabilitäts-Rang über der ADR — und **keine Historie**: `Letzte Änderung`
oben ist ein Frische-Marker, kein Protokoll. Die zeitliche Schicht lebt in
`docs/plan/planning/in-progress/roadmap.md` und den späteren Closure-Notizen.
Baseline-Regelwerk `modul-03-spec.md` §Ziel-Form: Architektur-Sicht.

---

## 1. Komponenten-Übersicht

Regeln dieser Sektion: **Hier werden die `ARC-*` für Komponenten vergeben** —
eine Zeile je Kasten des Diagramms, damit es *eine* Stelle gibt. Die Kennung
ist eine Adresse, damit ein Slice sagen kann, welche Komponente er
berührt; sie ist **keine** Anforderung. Gezählt wird fortlaufend je Datei —
§3 setzt die Reihe fort, statt neu zu beginnen (Baseline-Regelwerk
`grundlagen-source-precedence.md` §ID-Schema als Klammer, §Vergabe).

Die Architektur ist hexagonal (Ports & Adapters): Driving Adapters rufen
Inbound Ports auf; Application Services verwenden Outbound Ports; Driven
Adapters implementieren Outbound Ports. Für den Capture-Pfad ist PostgreSQL
Logical Replication **Driving** (über den Replication Stream); für die
WAL-Bestätigung ist PostgreSQL **Driven** (über den ReplicationAckPort) —
dieselbe Quelle steht auf beiden Seiten in unterschiedlichen Rollen.

```mermaid
flowchart TB
    PG[(PostgreSQL WAL)]
    Driving["Driving Adapters<br/>(Replication Stream · CLI · SQL · HTTP)"]
    Inbound["Inbound Ports<br/>(Use Cases)"]
    App["Application<br/>(Capture · Consumer · Retention · Konfiguration)"]
    Domain["Domain Core<br/>(Changes · Transaktionen · Positionen ·<br/>Consumer · Schemas · Policies)"]
    Outbound["Outbound Ports<br/>(Fähigkeiten)"]
    Driven["Driven Adapters<br/>(PostgreSQL Store · PostgreSQL ACK · Metadata ·<br/>Backfill-Snapshot-Leser · Backfill-Annahme ·<br/>File Spool · Telemetry)"]

    PG --> Driving
    Driving --> Inbound
    Inbound --> App
    App --> Domain
    App --> Outbound
    Outbound --> Driven
    Driven --> PG
```

| ID | Komponente | Rolle |
|---|---|---|
| `ARC-001` | Domain Core | Domänenobjekte und Invarianten: Source, SourceTable, ChangeTransaction, Change, SourcePosition, Consumer, ConsumerPosition, SchemaVersion, RetentionPolicy, Transformationsregel, Routing-Regel; pur, ohne Treiber |
| `ARC-002` | Application | Use-Case-Orchestrierung: Capture, Consumer-Verwaltung, Retention, Konfiguration |
| `ARC-003` | Inbound Ports | Fähigkeitsschnittstellen, über die Driving Adapters die Use Cases aufrufen |
| `ARC-004` | Outbound Ports | Fähigkeitsschnittstellen, über die Application Services technische Wirkungen anfordern |
| `ARC-005` | Driving Adapters | Technik → Use Case: Replication Stream, CLI, SQL-Funktionen/Views, später HTTP-/gRPC |
| `ARC-006` | Driven Adapters | Fähigkeit → Technik: PostgreSQL Store, PostgreSQL ACK, Metadata, Backfill-Snapshot-Leser (Bestand im Slot-Snapshot), Backfill-Annahme (Run-Zeile und Antragsvermerk in einer Transaktion), File Spool, Telemetry |
| `ARC-007` | Bootstrap | Composition Root: kennt als einzige Komponente konkrete Adapter und verdrahtet alles |

## 2. Schichten und Constraints

Regeln dieser Sektion: Welche ADR eine Layering-Regel verbindlich macht,
deklariert die ADR aufwärts in ihrem `Schärft:`-Feld — kein ADR-Bezug in dieser
Sicht (Baseline-Regelwerk `grundlagen-referenz-richtung.md` §Referenz-Richtung (SDP)).

Eine Schicht ist eine *Gruppierung* über Komponenten, keine eigene Sache:
Fällt sie mit einer Komponente zusammen, nennt die Zeile deren `ARC-*` aus §1;
umfasst sie mehrere, bleibt die Spalte leer und die Constraint gilt für alle.

| Komponente(n) | Schicht | Verantwortlichkeit | Darf importieren | Darf NICHT importieren |
|---|---|---|---|---|
| `ARC-001` | Domain | Domänenmodell, Invarianten, Retention-Policy | — | alles andere: Treiber, Frameworks, PostgreSQL, Dateisystem, Telemetrie |
| `ARC-003` / `ARC-004` | Ports | Schnittstellen der Use Cases und Fähigkeiten | Domain-Typen (`ARC-001`) | konkrete Adapter und Technologien |
| `ARC-002` | Application | Use Cases, Orchestrierung | Domain (`ARC-001`), Ports (`ARC-003`, `ARC-004`) | konkrete Adapter, Treiber-Frameworks |
| `ARC-005` | Driving | technische Ereignisse/Aufrufe → Use Cases | Inbound Ports (`ARC-003`), Domain-Typen (`ARC-001`), die erzeugte Vertragsfläche (`gen/`), aus der Schicht Ports das Logging und die Klassifikation von Fehlern und API-Token; allein der Replication Stream auch die Schema-Persistenz (`ARC-004`) | Domain-Interna, Driven Adapters, Application-Interna, alle übrigen Outbound Ports (`ARC-004`) |
| `ARC-006` | Driven | Fähigkeiten → technische Wirkungen | Outbound Ports (`ARC-004`), Domain-Typen (`ARC-001`), die erzeugte Vertragsfläche (`gen/`) | Driving Adapters, Inbound Ports |
| `ARC-007` | Bootstrap | Verdrahtung (Composition Root) | alles oben | — |

**Schema-Persistenz im Replication Stream.** Meldet die Quelle die Spaltenform
einer aktivierten Tabelle, liest der Stream deren aktuelle Schema-Version selbst,
ohne Use Case. Fehlt der Version die Spaltenform, trägt er sie nach; bei einer
kompatiblen Erweiterung registriert er eine neue Version. Bei jeder anderen
Änderung registriert er nichts, und die Erfassung endet mit einem Fehler. Das ist
die einzige Stelle, an der ein Driving Adapter einen Outbound Port benutzt;
Changes und Quell-Bestätigung laufen über Inbound Ports.

Abhängigkeiten zeigen nach innen: Adapters → Application → Domain. Die
Domain kennt keine PostgreSQL-, HTTP-, CLI-, Metrics- oder
Dateisystembibliotheken. Die Abhängigkeitsregel soll maschinell geprüft
werden (Import-Linting im CI); solange dieses Gate nicht existiert, ist
sie Review-Prüfpflicht.

## 3. Externe Abhängigkeiten

Regeln dieser Sektion: Auch die Schnittstelle zu einem externen System trägt
eine `ARC-*` — die Kennung benennt den *Berührungspunkt*, nicht das fremde
System (Baseline-Regelwerk `grundlagen-source-precedence.md` §ID-Schema als Klammer).

| ID | System | Rolle | Substituierbarkeit |
|---|---|---|---|
| `ARC-008` | PostgreSQL Logical Replication (`pgoutput`) | Änderungsquelle: der Replication Stream ist der Driving Adapter des Capture-Pfads | Output-Plugin als Standard ohne zusätzliche Extension; konkrete Bibliothek ist Infrastrukturdetail |
| `ARC-009` | PostgreSQL (Store) | persistenter CDC-Speicher (Referenzimplementierung des ChangeStore) | über den Outbound Port substituierbar; kein externer Broker für den Grundbetrieb erforderlich |
| `ARC-010` | Dateisystem | Spool für große offene Transaktionen | über den Outbound Port substituierbar; Crash-Verhalten testpflichtig |
| `ARC-011` | OTLP-Empfänger (OpenTelemetry-Protokoll) | Metriken (Push); keine Traces, keine Logs | über den Outbound Port substituierbar; Frameworks bleiben Infrastruktur |
| `ARC-012` | Systemzeit | Zeitquelle für zeitbasierte Retention, Change-Alter und CDC-Lag-Messung | über den Outbound Port substituierbar; Fake Clock in Application-Tests |
| `ARC-013` | NATS (Core, kein JetStream) | tabellen-granulares Wecksignal und optionaler Vollinhalts-Stream für neue Changes, additiv zum Lesezugriffsweg | über den Outbound Port substituierbar; optional — ohne konfigurierte Verbindung bleibt die Fähigkeit deaktiviert, kein Ersatz für die Nachvollziehbarkeit des bestehenden Zugriffswegs |

## 4. Sequenz-Diagramme

### Use-Case: LH-QA-REL-001.a — Persist-before-ACK (Capture)

```mermaid
sequenceDiagram
    participant PG as PostgreSQL (WAL)
    participant RS as Replication Stream (Driving, ARC-005)
    participant CIP as CaptureInboundPort (ARC-003)
    participant App as Application (ARC-002)
    participant CSP as ChangeStorePort (ARC-004)
    participant SA as PostgresChangeStoreAdapter (ARC-006)
    participant RAP as ReplicationAckPort (ARC-004)
    participant AA as PostgresReplicationAckAdapter (ARC-006)

    PG->>RS: pgoutput-Nachrichten
    RS->>CIP: dekodierte Ereignisse / vollständige Quelltransaktion
    CIP->>App: Capture
    App->>CSP: PersistTransaction (committed Quelltransaktion)
    CSP->>SA: dauerhaft speichern
    SA-->>CSP: COMMIT bestätigt
    App->>RAP: ACK(position)
    RAP->>AA: Position an Quelle bestätigen
    AA->>PG: WAL-Bestätigung
```

Die Bestätigung gegenüber PostgreSQL erfolgt ausschließlich über Positionen,
deren abhängige Changes bereits dauerhaft gespeichert wurden. Stream und ACK
dürfen dieselbe technische Verbindung verwenden, sind architektonisch
getrennte Rollen.

**Form der Row Images.** Der Replication Stream (Driving Adapter) konstruiert
die Row Images beim Zusammensetzen der Ereignisse einer Quelltransaktion, bevor
diese an die Application gehen: erst der Spaltenausschluss, dann die
Transformationsregeln der Tabelle. Damit steht die durch den Regelstand
bestimmte Form fest, bevor etwas serialisiert oder persistiert wird; Speicher,
SQL-Lesezugriff und Live-Wege sehen dieselbe Form, und der Backfill-Pfad nutzt
dieselbe Bild-Konstruktion. Eine Regel, die auf eine Change nicht anwendbar ist,
endet den Erfassungspfad mit der Fehlerklasse `schema` (§5): die Transaktion
wird weder persistiert noch bestätigt.

**Zustellziel der Change.** An derselben Stelle bestimmt die Routing-Regel
der Tabelle das Zustellziel einer Change, ebenfalls bevor etwas persistiert
wird: aus den Quellwerten vor der Transformation, als reine Funktion der
Domäne, ohne eine Change zu verwerfen. Das Ziel ist ein Label an der Change
(kein Teil des Row Images); ein Log trägt alle Ziele, und Speicher,
SQL-Lesezugriff und Live-Wege sehen dasselbe Ziel. Der Backfill-Pfad nutzt
dieselbe Bestimmung. Eine Routing-Regel, die auf eine Change nicht anwendbar
ist, endet den Erfassungspfad wie eine Transformationsregel mit der
Fehlerklasse `schema`.

**Leerlauf-Weg.** Trägt eine Keepalive-Nachricht der Quelle ein WAL-Ende hinter
der zuletzt bestätigten Position, während der Stream keine Quelltransaktion
offen hat, meldet der Replication Stream „Leerlauf bis Position" an die
Application; sie bestätigt die Position über denselben ReplicationAckPort, ohne
etwas zu persistieren. WAL, das keine Tabelle der Publication berührt, hält den
Slot damit nicht zurück. Inmitten einer Quelltransaktion und bei einem WAL-Ende
nicht hinter der bestätigten Position bestätigt der Stream nichts.

```mermaid
sequenceDiagram
    participant PG as PostgreSQL (WAL)
    participant RS as Replication Stream (Driving, ARC-005)
    participant IIP as IdleConfirmationInboundPort (ARC-003)
    participant App as Application (ARC-002)
    participant RAP as ReplicationAckPort (ARC-004)
    participant AA as PostgresReplicationAckAdapter (ARC-006)

    PG->>RS: Keepalive (WAL-Ende P)
    Note over RS: keine Quelltransaktion offen,<br/>P hinter der bestätigten Position
    RS->>IIP: Leerlauf bis P
    IIP->>App: ConfirmIdle
    App->>RAP: ACK(P), ohne PersistTransaction
    RAP->>AA: Position an Quelle bestätigen
    AA->>PG: WAL-Bestätigung
    App-->>RS: Ergebnis: bestätigte Position P
```

### Use-Case: LH-FA-REA-002 — Lesen ab Position

```mermaid
sequenceDiagram
    participant C as Consumer über CLI (ARC-005)
    participant RUC as ReadChangesUseCase (ARC-003/002)
    participant CSP as ChangeStorePort (ARC-004)
    participant SA as PostgresChangeStoreAdapter (ARC-006)

    C->>RUC: Lies ab Position (Bereich, Limit, Filter)
    RUC->>CSP: Changes ab Position
    CSP->>SA: deterministisch sortierte Abfrage
    SA-->>CSP: Changes
    CSP-->>RUC: Changes
    RUC-->>C: Ergebnis (begrenzt, sortiert)
```

Lesen verändert gespeicherte Positionen nicht.

Der SQL-Kanal (ARC-005) liest reine Projektionen — Views ohne
Entscheidungslogik — direkt gegen die gespeicherten Tabellen, ohne den
Umweg über `ReadChangesUseCase`/`ChangeStorePort`:

```mermaid
sequenceDiagram
    participant Q as Consumer über SQL (ARC-005)
    participant V as SQL-View (ARC-005, cdc-Schema)
    participant SA as gespeicherte Tabellen (ARC-006)

    Q->>V: SELECT … WHERE Bereich/Filter
    V->>SA: Projektion/Join über persistierte Daten
    SA-->>V: Zeilen
    V-->>Q: Ergebnis (begrenzt, sortiert)
```

Der Unterschied zum CLI-Kanal ist die Abwesenheit von Entscheidungslogik:
Eine Lese-View projiziert bereits validierte, bereits persistierte
Zustände; sie trifft keine Entscheidung, die dupliziert werden könnte.

### Use-Case: LH-FA-CON-004 — Consumer-ACK

```mermaid
sequenceDiagram
    participant C as Consumer über CLI/SQL (ARC-005)
    participant AUC as AcknowledgeConsumerUseCase (ARC-003/002)
    participant KSP as ConsumerStatePort (ARC-004)
    participant MA as PostgresMetadataAdapter (ARC-006)

    C->>AUC: Bestätige Position p
    AUC->>KSP: Position fortsetzen (regulär nur vorwärts)
    KSP->>MA: persistieren
    MA-->>KSP: bestätigt
    AUC-->>C: bestätigte Position
```

Reset ist eine explizite administrative Sonderoperation, keine reguläre ACK.

### Use-Case: LH-FA-CFG-001.a — Tabelle aktivieren (CLI, synchron)

Der CLI-Aufruf ruft `EnableTableUseCase` direkt auf und wartet auf dessen
Rückkehr — derselbe Aufbau wie `register-consumer`/`acknowledge-consumer`.

```mermaid
sequenceDiagram
    participant A as Administrator über CLI (ARC-005)
    participant EUC as EnableTableUseCase (ARC-003/002)
    participant SSP as SchemaStorePort (ARC-004)
    participant MA as PostgresMetadataAdapter (ARC-006)
    participant PG as PostgreSQL

    A->>EUC: Aktiviere Tabelle t
    EUC->>SSP: Replica Identity prüfen, Tabellen-/Schema-Registrierung
    SSP->>MA: Metadaten persistieren
    MA->>PG: Publication / Replication Slot verwalten
    MA-->>SSP: registriert
    SSP-->>EUC: aktiviert
    EUC-->>A: Status
```

### Use-Case: LH-FA-CFG-001.a — Tabelle aktivieren (SQL, asynchron)

Der SQL-Aufruf schreibt ausschließlich einen Antrags-Datensatz und
bestätigt „beantragt", nicht „aktiv" — der laufende Capture-Prozess trägt
einen Hintergrund-Zug, der offene Anträge liest, denselben
`EnableTableUseCase` wie der CLI-Pfad aufruft und sein Ergebnis im
Antrags-Datensatz vermerkt. Beide Pfade laufen über denselben Inbound
Port; nur der Aufrufweg zu ihm unterscheidet sich.

Die **Antragsart des Datensatzes wählt den Inbound Port** — neun Arten
laufen über diesen einen Weg:

| Antragsart | SQL-Funktion | Inbound Port |
|---|---|---|
| `enable` | `cdc.enable_table(...)` | `EnableTableUseCase` |
| `disable` | `cdc.disable_table(...)` | `DisableTableUseCase` |
| `exclude_column` | `cdc.exclude_column(...)` | `ExcludeColumnUseCase` |
| `include_column` | `cdc.include_column(...)` | `IncludeColumnUseCase` |
| `backfill` | `cdc.backfill_table(...)` | `BackfillTableUseCase` |
| `set_transformation` | `cdc.set_transformation(...)` | `SetTransformationUseCase` |
| `remove_transformation` | `cdc.remove_transformation(...)` | `RemoveTransformationUseCase` |
| `set_route` | `cdc.set_route(...)` | `SetRouteUseCase` |
| `remove_route` | `cdc.remove_route(...)` | `RemoveRouteUseCase` |

Die beiden Spalten-Antragsarten ([`LH-FA-CFG-005`](lastenheft.md)) rufen
denselben Administrations-Hintergrundzug auf demselben Antrags-Datensatz;
sie tragen keinen Tabellen-Bindungs- oder Publication-Zug, sondern den
Spaltennamen und die Spaltenexistenz-Prüfung (`ColumnExclusionPort`,
`ARC-004`). Der Hintergrund-Zug vermerkt das Ergebnis wie bei `enable`/
`disable` im selben Datensatz (`applied`/`failed` samt Fehlertext). Die beiden
Transformations-Antragsarten ([`LH-FA-CFG-007`](lastenheft.md)) nehmen
denselben Weg und tragen Regelname und Regelform; ihre Use Cases prüfen die
Konfliktfreiheit gegen den dauerhaften Regelstand und die Spaltenliste der
Quelltabelle, die ein Outbound Port (`ARC-004`) liefert, und lassen den
Regelstand bei einer Verletzung unverändert. Der Regelstand einer Tabelle wird
wie der Ausschlussstand aus den `applied`-Zeilen der Antragsarten abgeleitet
und bei jedem Anlegen einer Erfassungs-Bindung mitgeführt. Die beiden
Routing-Antragsarten ([`LH-FA-CFG-008`](lastenheft.md)) nehmen denselben Weg
mit eigenem Regelstand und eigenem Namensraum; ihre Use Cases prüfen die
Konfliktfreiheit gegen den dauerhaften Routing-Regelstand, die Spaltenliste der
Quelltabelle und den Ausschlussstand, und ein Spaltenausschluss prüft
umgekehrt gegen den Routing-Regelstand. Das
Diagramm unten zeigt den Weg am Beispiel `enable` (`EnableTableUseCase`); die
übrigen Antragsarten nehmen denselben Weg von der Antragsqueue über den
Hintergrund-Zug und wählen dort ihren Inbound Port. Die Antragsart `backfill`
weicht im Ergebnis ab: `applied` heißt „angenommen", die Ausführung läuft
außerhalb des Hintergrund-Zugs (nächster Abschnitt).

```mermaid
sequenceDiagram
    participant A as Administrator über SQL (ARC-005)
    participant AQ as Antragsqueue (ARC-006)
    participant AP as Administrations-Hintergrundzug (ARC-007)
    participant EUC as EnableTableUseCase (ARC-003/002)
    participant SSP as SchemaStorePort (ARC-004)
    participant MA as PostgresMetadataAdapter (ARC-006)
    participant PG as PostgreSQL

    A->>AQ: Antrag schreiben (Status offen) + Wecksignal
    AQ-->>A: Antrags-Kennung
    AP->>AQ: Wecksignal empfangen oder periodisch lesen
    AQ-->>AP: offene Anträge
    AP->>EUC: Aktiviere Tabelle t
    EUC->>SSP: Replica Identity prüfen, Tabellen-/Schema-Registrierung
    SSP->>MA: Metadaten persistieren
    MA->>PG: Publication / Replication Slot verwalten
    MA-->>SSP: registriert
    SSP-->>EUC: aktiviert
    EUC-->>AP: Status
    AP->>AQ: Antrag als erledigt vermerken
```

### Use-Case: LH-FA-CAP-009.a — Bestand als Backfill überführen

Der Backfill des Tabellenbestands ([`LH-FA-CAP-009`](lastenheft.md)) trennt
**Annahme** und **Ausführung**. Die Annahme läuft im
Administrations-Hintergrundzug und blockiert nicht auf der Kopie; die
Ausführung liegt bei einem einzelnen Backfill-Worker (eine Goroutine, ein Run
zugleich). Die Annahme und die Aufnahme:

```mermaid
sequenceDiagram
    participant A as Administrator über SQL (ARC-005)
    participant AQ as Antragsqueue (ARC-006)
    participant AP as Administrations-Hintergrundzug (ARC-007)
    participant BUC as BackfillTableUseCase (ARC-003/002)
    participant AdP as Annahme-Port (ARC-004)
    participant AdA as Backfill-Annahme (ARC-006)
    participant W as Backfill-Worker (ARC-007)

    A->>AQ: Antrag `backfill` schreiben (Status offen) + Wecksignal
    AP->>AQ: offene Anträge lesen
    AQ-->>AP: Antrag
    AP->>BUC: Backfill für Tabelle t beantragt
    BUC->>BUC: Vorbedingungen prüfen (Tabelle aktiviert und gebunden), Zeilenzahl schätzen
    BUC->>AdP: Antrag annehmen
    AdP->>AdA: eine Transaktion
    Note over AdA: kein aktiver Run derselben Tabelle prüfen,<br/>Run-Zeile `queued` einfügen,<br/>Antrag `applied` vermerken — Commit oder Rollback
    AdA-->>BUC: angenommen
    AP->>W: Wecksignal (im Prozess)
    Note over W: Aufnahme auch beim Prozessstart
```

Die Vorbedingungs-Prüfung und die Schätzung liegen **vor** der Annahme; ein
Vorbedingungs-Fehler endet den Antrag `failed` und hinterlässt keine
Run-Zeile. Annahme und Antragsvermerk sind eine Transaktion: nach einem Absturz
zwischen den beiden Schritten bleibt entweder beides bestehen oder beides
aus, ein angenommener Antrag hat damit immer seine Run-Zeile und ein Antrag
ohne Run-Zeile bleibt wiederholbar. Die Rolle des Administrations-Anschlusses legt die Zeile an, die
Rolle des Capture-Anschlusses schreibt sie nur fort.

Beim Prozessstart läuft zuerst der Bindungsaufbau der Composition Root, dann
der Abgleich `running` → `interrupted`, dann startet der Worker und liest die
`queued`-Runs seiner Quelle in Antragsreihenfolge; danach wartet er auf das
nächste Wecksignal. Ein `interrupted`-Run wird nicht aufgenommen. Die
Ausführung eines Runs:

```mermaid
sequenceDiagram
    participant W as Backfill-Worker (ARC-007)
    participant BUC as BackfillTableUseCase (ARC-003/002)
    participant RZP as Run-Zustands-Port (ARC-004)
    participant SP as Snapshot-Port (ARC-004)
    participant SA as Backfill-Snapshot-Leser (ARC-006)
    participant BW as Backfill-Schreiber-Port (ARC-004)
    participant PG as PostgreSQL

    W->>BUC: nächsten `queued`-Run ausführen
    BUC->>BUC: Bindung und Publication erneut prüfen
    BUC->>RZP: Status `running`
    BUC->>SP: Snapshot öffnen
    SP->>SA: Snapshot öffnen
    SA->>PG: temporärer Slot mit Snapshot-Export → Position X
    SA->>PG: Transaktion (REPEATABLE READ) mit importiertem Snapshot
    SA->>PG: Lesesperre auf die Tabelle, Umschreib-Prüfung
    SA-->>BUC: Position X
    loop je Block begrenzter Größe
        SA-->>BUC: Zeilen des Blocks
        BUC->>BW: Block als Transaktion auf Position X vormerken
        BUC->>RZP: Fortschritt (außerhalb der Daten-Transaktion)
    end
    BUC->>BUC: Bindung, Ausschluss- und Regelstand erneut prüfen (fail-closed)
    BUC->>BW: ein Commit aller Blöcke, Run `completed`
    BW->>PG: eine Store-Transaktion
    BUC-->>W: fertig, Wecksignal je Tabelle
```

Sichtbar für Leser ist bis zum Commit nur der Fortschritt der Run-Zeile, die
kopierten Changes werden mit dem einen Commit sichtbar. Eine Abweichung bei der
Fail-closed-Prüfung rollt alle Blöcke zurück und der Run endet `failed`; ein
Prozessende oder ein Verbindungsverlust rollt sie ebenfalls zurück, der Run
bleibt `running` und wird beim nächsten Prozessstart `interrupted`. Die
Lesesperre gilt bis zum Ende der Lese-Transaktion: eine DDL mit exklusiver
Sperre wartet bis dahin, und der Run wartet an der Sperranweisung, solange eine
fremde Transaktion die Tabelle exklusiv hält. Die Umschreib-Prüfung vergleicht
die Datei der Tabelle im Snapshot mit dem aktuellen Katalog; wurde die Tabelle
zwischen Snapshot-Export und Lesesperre umgeschrieben, endet der Run `failed`
mit der Klasse `transient` und ohne Change, und ein neuer Antrag beginnt neu.
Ist eine Transformations- oder Routing-Regel der Tabelle auf die Spalten des
Snapshots nicht anwendbar, endet der Run `failed` mit der Klasse `schema`,
bevor die erste Zeile gelesen wird; der Erfassungspfad bleibt davon
unberührt. Der Snapshot-Leser
trägt den Snapshot-Export, den Import, die Lesesperre und die Umschreib-Prüfung;
der Worker arbeitet auf eigenen Verbindungen, der Capture-kritische Pfad bleibt
unberührt.
Backfill-Changes gehen nicht in den Live-Stream: sie werden über den
bestehenden Lesezugriffsweg gelesen; das Wecksignal nach dem Commit wird über
denselben Port gesendet wie das der WAL-Changes.

### Use-Case: LH-FA-SST-010 — Metrik-Export (periodisch)

```mermaid
sequenceDiagram
    participant B as Bootstrap-Takt (ARC-007)
    participant EUC as ExportMetricsUseCase (ARC-002)
    participant MP as MetricsReadPort (ARC-004)
    participant MA as PostgresMetricsAdapter (ARC-006)
    participant XP as MetricExportPort (ARC-004)
    participant OA as OtlpAdapter (ARC-006)
    participant OC as OTLP-Empfänger (ARC-011)

    B->>EUC: Takt, in eigener Goroutine
    EUC->>MP: Kennzahlen lesen
    MP->>MA: Sicht der Betriebsschnittstelle lesen (Leserolle)
    MA-->>MP: Kennzahlen
    EUC->>XP: Kennzahlen samt zuletzt gemessenem WAL-Rückstand übertragen
    XP->>OA: übertragen, mit Frist
    OA->>OC: Metrik-Anfrage
    OC-->>OA: angenommen oder Fehlschlag
    OA-->>EUC: Ergebnis
    EUC-->>B: Ergebnis (nur Log-Eintrag)
```

Der Export ist **nie blockierend**: er läuft in einer eigenen Goroutine,
hat je Versuch eine Frist und keine Warteschlange — der nächste Takt ist die
Wiederholung. Ein Fehlschlag, beim Lesen wie beim Übertragen, wird nur
protokolliert; Erfassungspfad, Persistierung, Bestätigung und Health-Zustand
bleiben unberührt. TLS und Token-Prüfung der Netzwerk-Schnittstellen sind
Eigenschaften der Driving Adapters (`ARC-005`), keine eigene Komponente.

## 5. Fehlermodelle und Resilienz

| Fehlerquelle | Behandlung-Schicht | Logging |
|---|---|---|
| Replication-Stream-/Slot-Störung (`ARC-008`) | Driving Adapter übersetzt in die Klasse `replication`; Application entscheidet über kontrollierte Fortsetzung mit begrenztem Backoff | strukturiert mit Klassen-Feld; Schwellen beobachtbar (§3, `cdc_wal_retention_bytes`) |
| Persistenzfehler im ChangeStore (`ARC-009`) | Driven Adapter meldet Klasse `storage`; Application setzt keinen Source-ACK — Wiederholung wird gegenüber Datenverlust bevorzugt | strukturiert mit Klassen-Feld |
| Dekodier- und Schemafehler, auf eine Change nicht anwendbare Transformations- oder Routing-Regel | Adapter melden Klasse `schema`; sichtbarer Fehler, kein stillers Überspringen und keine stille Fehlinterpretation; die Regel wird nie übersprungen, die Change nie roh ausgeliefert und nie an ein Standardziel geleitet | strukturiert mit Klassen-Feld |
| Berechtigungsfehler | Adapter melden Klasse `permission`; sichtbarer Fehler, kein stiller Retry | strukturiert mit Klassen-Feld |
| Konfigurationsfehler | Bootstrap meldet Klasse `configuration` beim Start; kein Start im falschen Stand | strukturiert mit Klassen-Feld |
| Unerwarteter interner Fehler | Klasse `internal`; kontrollierter Neustart und Fortsetzung aus persistierten Zuständen | strukturiert mit Klassen-Feld |

Die Fehlerklassen sind die sieben stabilen Kategorien aus dem Pflichtenheft
([`SPEC-008`](pflichtenheft.md)); Adapter übersetzen technische Fehler in diese Kategorien,
entscheiden aber nicht über Wiederholung — das liegt in der Application.
Logs enthalten keine Credentials.
