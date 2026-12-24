# `make a-check` — prüft die Hexagon-Schichten-Edges gegen den Go-Baum

## Vertrag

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
Domain, Ports, Use Cases und jedes weitere Paket unter `internal/application/`
lesen die Wanduhr nicht direkt
(`forbidden-construct`, in der Schicht `ports` `port-impurity`;
[`ADR-0165`](../../docs/plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md)).
Dateien unter `composition_root` sind von diesen Regeln ausgenommen, darunter
vier einzeln genannte Tests der HTTP- und gRPC-Adapter.

## Grenze — was das Grün nicht abdeckt

1. **Abdeckung folgt dem Baum** — Layer-Globs matchen nur vorhandene Dateien;
   eine Datei ohne Schicht fällt unter den Abdeckungs-Hinweis (kein
   Exit-Wechsel, aber auf stderr lesbar). Ein Glob-Nachzug, der nur den
   §2-Komponentensatz verfeinert, ist eine `.a-check.yml`-Änderung; eine
   Gruppe aufzunehmen, die §2 nicht als Komponente führt, **mit einer
   Import-Berechtigung**, ist eine Erweiterung der Architekturregel und
   braucht eine ADR ([`ADR-0068`](../../docs/plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md)).
2. **Auflösungs-Hinweis ist kein Grün** — löst kein Symbol auf eine Schicht
   auf, meldet der Lauf einen Hinweis; „alles grün“ sagt dann nichts über
   einen Prüfbereich. Beobachten, nicht durchwinken.
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Schicht (`http` und `grpc`, oder
   zwei Driven Adapter); ein Driven Adapter, der einen Inbound Port importiert;
   ein anderer Outbound Port als `SchemaStorePort` im Replication Stream; ein
   Outbound Port, den ein anderes Paket unter `port/` als `inbound` (etwa
   `apifault`) per Alias an einen Driving Adapter weiterreicht;
   Importe zwischen Paketen ohne eigene Schicht, die beide unter
   `internal/application/` liegen oder beide außerhalb von
   `internal/application/` und `internal/adapters/`, etwa `internal/util` nach
   `internal/bootstrap`; ein Import eines Pakets unter `cmd/` oder
   `test/integration/`; ein Import einer anderen Schicht in
   unüblicher Schreibweise, etwa als Rohstring oder hinter `;`. Das
   Wanduhr-Verbot sucht die Muster aus `.a-check.yml` als Text je Zeile, ohne
   Kommentare; Importe und Symbole kennt es nicht. Ungemeldet bleibt deshalb
   jede Schreibweise, in der das Muster nicht zusammenhängend dasteht, etwa ein
   Rohstring-Import von `time` in der Domain, ein Alias, ein Punkt-Import oder
   ein Umbruch nach `time.` in Ports und Use Cases. Diese Fälle bleiben
   Review-Prüfpflicht. Umgekehrt wird jeder Text gemeldet, der das Muster
   enthält, etwa ein Zeichenketten-Literal oder `uptime.Now`.
4. **Kein Runtime-Urteil** — der Lauf liest Quellen; Verhalten (Reihenfolge,
   Persistenz) prüfen Tests, nicht a-check. Permanent.

**Wie groß der Ausschnitt ist, sagt das Kommando, nicht diese Datei:**
`docker run --rm --network none -v "$PWD:/src:ro" <A_CHECK_IMAGE> /src`
über die `layers`-Globs der `.a-check.yml`; die Zeile „gesamt: 0 Befund(e)“
sagt etwas über diesen Ausschnitt, nicht über das Repo.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | keine Verstöße im Ausschnitt |
| 1 | mindestens ein Befund (`pfad:zeile: regel: meldung`) |
| 2 | Nutzungs-/Konfigurationsfehler — `.a-check.yml` strikt dekodiert, unbekannte Schlüssel brechen ab |

Hinweise (Abdeckung, Grenze, Auflösung) sind kein Befund und wechseln den
Exit nicht — sie stehen auf stderr und sind zu lesen, nicht zu ignorieren.

## Sperren

- Kein gültiges Image-Digest (`A_CHECK_IMAGE`-Platzhalter) — das Fragment
  bricht ab, bevor es scannt; Pin-Hebung = bewusster Commit.

## Bindung

[`ADR-0041`](../../docs/plan/adr/README.md) (Maschinenform der §2-Constraints,
supersedes [`ADR-0036`](../../docs/plan/adr); Änderungs-Ausnahmeklausel
gefasst durch [`ADR-0068`](../../docs/plan/adr/0068-wegwerf-clients-begrenzte-import-berechtigung.md)) ·
[`ADR-0165`](../../docs/plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) ·
[`ADR-0166`](../../docs/plan/adr/0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md) ·
[`ADR-0167`](../../docs/plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md) ·
`.a-check.yml` (deklarativer Stand) · Image-Digest in
`a-check.mk` (Pin-Hebung = bewusster Commit).
