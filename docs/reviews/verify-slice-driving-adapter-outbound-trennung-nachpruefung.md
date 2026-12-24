# Nachprüfung slice-driving-adapter-outbound-trennung

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-24 · **Stand:** `50ec69f8`, Diff `48090f54..50ec69f8` (3 Commits), nicht gepusht.
**Gegenstand:** die Antworten auf V-1 bis V-3 der [Verifikation](verify-slice-driving-adapter-outbound-trennung.md), sonst nichts. DB-Tests und große Matrix sind nicht wiederholt: Go-Code und Regeln sind unverändert.
**Bezug:** [`ADR-0168`](../plan/adr/0168-auffangschicht-application-und-import-saetze-der-api-adapter.md), [`ADR-0167`](../plan/adr/0167-a-check-schichten-ohne-luecke-unter-internal.md), [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md); Verdikt [`architect-verdict-adr-0168-nachtrag.md`](architect-verdict-adr-0168-nachtrag.md).

## Verdikt: HÄLT

V-1 und V-2 sind geschlossen, neue Befunde gibt es nicht. Dem Push steht aus Sicht der Verifikation nichts entgegen, sofern `make gates` am letzten Commit grün ist; dieser Lauf steht in der Rückmeldung.

## 1. V-1 — ADR nach `Accepted` geändert

| Prüfung | Ergebnis |
|---|---|
| `ADR-0167` gegen `0ea29659` | byte-gleich (`cmp`) |
| `ADR-0168` gegen die Änderungen aus `dacd8862` | vollständig: Auffangschicht `application`, ihre Wanduhr-Zeile, die Ablösung der vier Import-Sätze, die verworfene Alternative mit dem Verbot auf `internal`, die Messwerte 789, 1066 und 1096 (übernommen, wie in `ADR-0168` und im früheren Verdikt genannt) |
| `Supersedes` | richtig: `ADR-0167` nur in Zahl und Liste der Auffangschichten; `ADR-0057` Teilfrage 4, `ADR-0061` Teilfrage 2, `ADR-0130` und `ADR-0131` nur im Import-Satz. Die Zeile `inbound` des Wanduhr-Verbots bleibt bei `ADR-0167` |
| ADR-Index | `ADR-0168` eingetragen; die vier älteren ADRs und `ADR-0167` verweisen auf sie |
| andere `Accepted` ADRs | keine geändert: Über `65ac11a0..50ec69f8` kommen nur `ADR-0167` und `ADR-0168` hinzu, dazu der Index |
| Verweise | `.a-check.yml`, §Vertrag und §Bindung des Vertrags, `harness/README.md` und Slice-Plan nennen `ADR-0168`, wo das Verdikt §2 es vorgibt; der Satz zu Paketen ohne eigene Schicht bleibt bei `ADR-0167` |

## 2. V-2 — §Grenze Punkt 3

**Wortgleichheit:** Punkt 3 ist in Verdikt, Vertrag und Plan byte-gleich (26 Zeilen, `cmp`). Der Wanduhr-Satz ist in Verdikt und Vertrag byte-gleich; im Plan stehen die zwei Kennungen ohne Link, wie dort angekündigt. Der Konfigurationsblock im Plan ist byte-gleich mit `.a-check.yml`.

**Konfiguration:** Ohne Kommentarzeilen ist `.a-check.yml` gleich dem Stand `48090f54`; geändert ist eine Kennung in einem Kommentar.

**Eigene Messungen:** a-check am Pin aus `a-check.mk` (`dee4e097…`), Aufruf wie dort, je Fall eine Kopie von `50ec69f8` im Scratchpad, Exit-Codes direkt gelesen. Bestand: Exit 0.

| Klasse | Exit 0 | Exit 1 |
|---|---|---|
| Ziel in keiner Schicht | `pgx` in `application/helper`; `net/http` in `domain/model`; `cmd/teil` im Use Case; ein neues `pkg/neu` in `driving/http` | `time` in `domain/model` (`forbidden-construct`) |
| dieselbe Schicht | `http` → `grpc`; `natsstream` → `natsnotify`; `internal/util` → `internal/bootstrap` | — |
| Auffangschicht `adapters` | `pgutil` ↔ `pgutil/sub` | `pgutil` und `pgutil/sub` → `zweites`; `internal/adapters` → `pgutil` (je `lateral-adapter`) |
| Kante weiter als die Regel | `natsstream` → `port/inbound`; `ChangeStorePort` in `replication/receive` | — |
| Weiterreichen | Alias auf `SchemaStorePort` in `apifault`; `driving/http` darf `apifault` über seine Kante importieren | — |
| unübliche Schreibweise | `port/outbound` in `driving/http` als Rohstring und hinter `;` | derselbe Import in normaler Form (`wrong-direction`) |
| Wanduhr in `application/helper` | Alias, Punkt-Import, Umbruch, Kommentar | `time.Now()`, das Literal `"time.Now"`, `uptime.Now()` (je `forbidden-construct`) |
| Wanduhr in `domain/model` | `uptime.Now()`, Rohstring-Import von `time` | Alias-Import von `"time"`, das Literal `"time"` (je `forbidden-construct`) |

Jede Klasse hält an mindestens einem Fall. Die Breite „aus jeder Schicht“ ist aus Verdikt §4 übernommen; die große Matrix der Verifikation widerspricht ihr nicht.

## 3. Weitere Läufe

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `25 Zeilen stimmen` |
| `make commit-traceability RANGE=65ac11a0..50ec69f8` | 0 | — |

## 4. Offen vor der Closure

- V-3 (INFO): Plan-Kopf und §1 sagen weiter, `spec/architecture.md` sei schon mit `ADR-0166` nachgezogen. Der Planner nennt die Abweichung in §7.
- Ausgang für `BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot`: Nutzer.
- Läufe `ci` und `e2e` (PostgreSQL 17 und 18) nach dem Push lesen.
- Haken „Review durchgeführt“, Closure-Notiz mit Lerneintrag, Register, Risiko-Ausgänge, Paarungen: Planner.
