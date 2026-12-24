# Architect-Verdikt — ADR-0167 zurückgesetzt, ADR-0168, Schlussfassung von §Grenze Punkt 3

**Datum:** 2026-12-24 · **Stand:** `48090f54` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:** V-1 und V-2 der
[Verifikation](verify-slice-driving-adapter-outbound-trennung.md).

**Bezug:** [`ADR-0168`](../plan/adr/0168-auffangschicht-application-und-import-saetze-der-api-adapter.md) ·
[`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md) ·
[`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) ·
[`AGENTS.md`](../../AGENTS.md) §3.5.

**Geltung:** Wo das [Verdikt zur Schlussfassung](architect-verdict-adr-0166-schlussfassung.md)
(§3, §5) dem widerspricht, gilt dieses. Die Regeln in `.a-check.yml` bleiben.

## 1. V-1 — eine angenommene ADR wurde geändert

Trifft zu. `AGENTS.md` §3.5 bindet die Unveränderlichkeit an `Accepted`, nicht an den
Push. `dacd8862` hat `ADR-0167` inhaltlich geändert.

- `ADR-0167` hat wieder den Inhalt aus `0ea29659`, byte-gleich (Blob `4a7ecf4f`).
- Was `dacd8862` hinzugefügt hatte, steht in `ADR-0168`: die Auffangschicht
  `application` mit ihrer Wanduhr-Zeile und die Ablösung der Import-Sätze in
  `ADR-0057`, `ADR-0061`, `ADR-0130` und `ADR-0131`.
- Wo §5 des früheren Verdikts dafür `ADR-0167` nennt, ist `ADR-0168` gemeint.

## 2. Verweise, die auf `ADR-0168` zeigen

| Datei | Stelle | Änderung |
|---|---|---|
| `.a-check.yml` | Kommentar über `internal`, `application`, `adapters` | `(ADR-0167)` → `(ADR-0168)` |
| `harness/sensors/a-check.md` | §Vertrag, Satz zur Wanduhr | `ADR-0168` zusätzlich, Text unten |
| `harness/sensors/a-check.md` | §Vertrag, Satz „Ein Paket unter `internal/` ohne eigene Schicht“ | bleibt bei `ADR-0167` |
| `harness/sensors/a-check.md` | §Bindung | `ADR-0168` zusätzlich hinter `ADR-0167` |
| `harness/README.md` | Zeile `make a-check` | `ADR-0168` zusätzlich hinter `ADR-0167` |
| Slice-Plan | Bezug, zitierte Konfiguration, zitierter Vertrag, zitierte Bindungen | wie die Dateien oben; im Bezug `ADR-0168` zusätzlich |

§Vertrag, Satz zur Wanduhr:

```markdown
Domain, Ports, Use Cases und jedes weitere Paket unter `internal/application/`
lesen die Wanduhr nicht direkt
(`forbidden-construct`, in der Schicht `ports` `port-impurity`;
[`ADR-0165`](../../docs/plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md),
[`ADR-0168`](../../docs/plan/adr/0168-auffangschicht-application-und-import-saetze-der-api-adapter.md)).
```

## 3. V-2 — §Grenze Punkt 3, vollständig

Trifft zu. Die Fassung nennt Klassen statt Orte:

```markdown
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

## 4. Messungen

a-check am Pin aus `a-check.mk` (`dee4e097…`), Konfiguration und Go-Baum von
`48090f54`, eingebaute Go-Dateien; „grün“ heißt kein Befund für die Datei.

| Aussage | Probe | Ergebnis |
|---|---|---|
| Ziel ohne Schicht | `pgx`, `net/http`, `cmd/teil`, `test/integration` und ein neues `pkg/neu`, importiert aus je einem Paket aller 14 Schichten | 70 von 70 grün |
| dieselbe Schicht | mindestens ein Import in jeder der 13 Schichten außer `adapters`, darunter sechs in ein Unterverzeichnis | alle grün |
| `adapters`, dasselbe Verzeichnis | `pgutil` ↔ `pgutil/sub`, `pgutil/a` → `pgutil/b` | grün |
| `adapters`, verschiedene Verzeichnisse | `pgutil` → `zweites` und `zweites/sub`, `pgutil/sub` → `zweites` und `zweites/sub`, `internal/adapters` ↔ `pgutil`, `internal/adapters` → `zweites/sub` | `lateral-adapter` |
| Kante weiter als die Regel | `driven/natsstream` → `port/inbound`; `replication/receive` → `port/outbound` | grün |
| Weiterreichen | Alias auf `SchemaStorePort` in `apifault`, `apiauth` und `logport`, benutzt in `driving/http` (Stand `ffa226c0` mit denselben Regeln) | grün |
| unübliche Schreibweise | Rohstring und `;` für ein verbotenes Ziel, aus sieben Schichten | grün; derselbe Import normal oder mit Aliasnamen `wrong-direction` |
| Wanduhr, ungemeldet | Alias, Punkt-Import, Umbruch, Leerzeichen um den Punkt und Kommentar, an acht Orten unter `internal/application` samt `helper` und `helper/sub`; Rohstring-Import in zwei Domain-Paketen | grün |
| Wanduhr, gemeldet | `time.Until`, das Literal `"time.Now"` und `uptime.Now()` an denselben acht Orten; Alias- und Punkt-Import von `"time"` und das Literal `"time"` in der Domain | Befund |
| außerhalb der Domain | `uptime.Now()` in der Domain | grün |
