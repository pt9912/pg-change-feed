# ADR-0168: Auffangschicht `application` für das Wanduhr-Verbot; ältere Import-Sätze zu HTTP und gRPC abgelöst

**Status:** Accepted — Supersedes
[`ADR-0167`](0167-a-check-schichten-ohne-luecke-unter-internal.md) (nur in
Entscheidung 1 Zahl und Liste der Auffangschichten) · Supersedes
[`ADR-0057`](0057-http-grpc-api.md) Teilfrage 4,
[`ADR-0061`](0061-http-sse-zusaetzlich-zu-grpc.md) Teilfrage 2,
[`ADR-0130`](0130-grpc-verwaltungs-api-neun-rpcs.md) und
[`ADR-0131`](0131-grpc-readchanges-zehnter-rpc.md) (in allen vieren nur der Satz,
der HTTP- oder gRPC-Adapter importiere „ausschließlich“ Inbound Ports und
Domain-Typen). Alles Übrige bleibt in Kraft.

**Datum:** 2026-12-24

**Autor:** pt9912 (Architect-Rolle, Modul 8)

**Bezug:**
[`ADR-0167`](0167-a-check-schichten-ohne-luecke-unter-internal.md) ·
[`ADR-0166`](0166-driving-adapter-ohne-outbound-ports-ausser-replication-stream.md)
(was ein Driving Adapter importieren darf) ·
[`ADR-0165`](0165-wanduhr-verbot-maschinell-ueber-a-check.md) (Wanduhr-Verbot)

**Schärft:** [`architecture.md §2`](../../../spec/architecture.md) (Schichten
und Constraints)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md`
§Ziel-Form: ADR (MADR).

---

## Kontext

`ADR-0165` verbietet den Aufruf der Wanduhr in ganz `internal/application/**`.
Geprüft wird das nur unter `port/` und `usecase/`. In einem anderen Paket dort, etwa
`internal/application/helper`, bleibt `time.Now()` ohne Befund und seit der
Auffangschicht `internal` aus `ADR-0167` auch ohne Hinweis. Im Bestand gibt es kein
solches Paket.

Außerdem beschränken vier ältere ADRs den HTTP- oder gRPC-Adapter noch auf Inbound
Ports und Domain-Typen. `ADR-0166` Entscheidung 1 erlaubt auch `gen/**`, `apiauth`,
`apifault` und `logport`, nennt die vier Sätze aber nicht als abgelöst.

## Entscheidung

1. **`internal/application/**` bekommt eine eigene Auffangschicht `application`,**
   neben `internal` und `adapters` aus `ADR-0167` und wie sie ohne Kante. Sie nimmt
   dort auf, was nicht unter `port/` oder `usecase/` liegt.
2. **Das Wanduhr-Verbot aus `ADR-0165` bekommt eine Zeile für `application`.** Damit
   gilt es in a-check für ganz `internal/application/**`.
3. **Was der HTTP- und der gRPC-Adapter importieren dürfen, sagt allein `ADR-0166`
   Entscheidung 1.**

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — die Lücke als Grenze im Vertrag nennen | keine Arbeit an der Konfiguration | die Prüfung bleibt enger als `ADR-0165` |
| B — das Verbot auf die Auffangschicht `internal` legen | keine weitere Schicht | verbietet die Wanduhr auch in `internal/util`; das verlangt `ADR-0165` nicht |
| **C — eigene Auffangschicht `application` (gewählt)** | das Verbot gilt genau dort, wo `ADR-0165` es verlangt | eine Schicht mehr in `.a-check.yml` |

## Konsequenzen

- Positiv: Regel und Prüfung decken denselben Bereich.
- Neutral: Importe zwischen einem Paket in `application` und einem, das nur in
  `internal` liegt, sind jetzt ein Befund. Im Bestand gibt es keinen.
- Folgepflicht: `slice-driving-adapter-outbound-trennung` trägt diese Kennung in
  Konfiguration und Vertrag nach.

## Fitness Function (falls maschinell prüfbar)

Gemessen mit a-check v0.26.0 (`dee4e097…`) auf Kopien von `ffa226c0`; Go-Code und
Regeln sind bis `48090f54` dieselben wie in der geprüften Fassung. Die Matrix besteht
aus 1677 eingebauten Go-Dateien: 39 Verzeichnisse importieren je die 38 anderen,
`pgx` und `net/http` und rufen `time.Now`, `time.Since` und `time.Until` auf. Rot
heißt Befund.

| Tooling | Regel | Make-Target |
|---|---|---|
| a-check, Bestand | **Gemessen:** `gesamt: 0 Befund(e)`, Exit 0 | `make a-check` |
| a-check `forbidden_constructs` | **Gemessen**, rot: die drei Wanduhr-Aufrufe in `internal/application/helper`. Ohne die Zeile `application` bleibt `time.Now()` dort grün. In `internal/util` und `internal/bootstrap` bleibt es erlaubt | `make a-check` |
| a-check, kein Verlust | **Gemessen** an der Matrix: Jede Datei, die mit `.a-check.yml` aus `65ac11a0` (789 rot) oder aus `ffa226c0` (1066 rot) rot war, ist weiter rot (jetzt 1096). Andere Importpaare: *hergeleitet* aus Globs und Kanten | `make a-check` |

## Re-Evaluierungs-Trigger

- Ein Paket unter `internal/application/` außerhalb von `port/` und `usecase/` soll
  Domain oder Ports benutzen. Dann bekommt es eine eigene Schicht, und die Sicht ist
  zu ergänzen.

Andernfalls permanent.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-24 | Accepted — Anlass: Befunde N-1 und N-2 des Re-Reviews und V-1 der Verifikation zu `slice-driving-adapter-outbound-trennung` | [`ADR-0167`](0167-a-check-schichten-ohne-luecke-unter-internal.md) |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
