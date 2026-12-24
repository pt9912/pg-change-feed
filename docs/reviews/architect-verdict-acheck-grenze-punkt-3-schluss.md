# Architect-Verdikt — Schlussfassung für `harness/sensors/a-check.md` §Grenze Punkt 3

**Datum:** 2026-12-24 · **Stand:** `1b632fe1` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:**
[Review zu `slice-acheck-wanduhr-verbot`](review-slice-acheck-wanduhr-verbot.md) F-1, F-2.

**Bezug:** [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) ·
[`AGENTS.md`](../../AGENTS.md) §4 ·
[voriges Verdikt](architect-verdict-acheck-grenze-punkt-3.md), dessen §1 dieser
Text ersetzt.

**Verdikt: Beide Befunde treffen zu.** Punkt 3 nennt jetzt die **Klasse** und ihre
Ursache statt einer Liste einzelner Formen. Das genügt `AGENTS.md` §4: Eine Form,
die unter eine genannte Klasse fällt, ist als Grenze genannt; ein weiterer Fund
derselben Klasse braucht keinen Nachtrag. Nachzutragen ist nur, was die Klasse
nicht deckt. `ADR-0165` bleibt unberührt; sie nimmt das Textmuster als Grenze an.

## 1. Ersatztext für Punkt 3, vollständig

```text
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Seite; ein Driven Adapter, der
   einen Inbound Port importiert; ein Import von `internal/bootstrap`; ein
   Import einer anderen Schicht in unüblicher Schreibweise, etwa als Rohstring
   oder hinter `;`. Das Wanduhr-Verbot sucht die Muster aus `.a-check.yml` als
   Text je Zeile, ohne Kommentare; Importe und Symbole kennt es nicht.
   Ungemeldet bleibt deshalb jede Schreibweise, in der das Muster nicht
   zusammenhängend dasteht, etwa ein Rohstring-Import von `time` in der Domain,
   ein Alias, ein Punkt-Import oder ein Umbruch nach `time.` in Ports und Use
   Cases. Diese Fälle bleiben Review-Prüfpflicht. Umgekehrt wird jeder Text
   gemeldet, der das Muster enthält, etwa ein Zeichenketten-Literal oder
   `uptime.Now`.
```

Der Kommentar in `.a-check.yml` bleibt: Er nennt die Ursache („Die Muster sind
Text“) und den Alias als einen Fall.

## 2. Messung

a-check v0.26.0 (`dee4e097…`), Kopie von `1b632fe1`; je Fall eine eingebaute Datei.
Bestand: `gesamt: 0 Befund(e)`, Exit 0. „Ports“ heißt hier `port/outbound`, „Use
Case“ `usecase/capture`, „Domain“ `domain/model`.

| Aussage | Gefahrener Fall | Ergebnis |
|---|---|---|
| Treiber | `pgx` in Domain, Ports, Use Case | kein Befund |
| Adapter derselben Seite | `http` → `grpc`; `natsstream` → `natsnotify` | kein Befund |
| Driven Adapter → Inbound Port | `natsstream` → `port/inbound` | kein Befund |
| `internal/bootstrap` | aus Domain, Ports, Use Case, `http`, `natsstream` | kein Befund |
| unübliche Schreibweise | Domain → Driven Adapter als Rohstring und hinter `;` | kein Befund |
| Text je Zeile | `time.Now()` direkt | ein Befund, Exit 1 |
| | `time.` und `Now()` auf zwei Zeilen | kein Befund |
| ohne Kommentare | `var a = 1 // time.Now()` | kein Befund |
| | `time./*x*/Now()` | ein Befund, Exit 1 |
| Muster nicht zusammenhängend | Rohstring-Import von `time` in der Domain | kein Befund |
| | Alias, Punkt-Import, `time. Now()` | kein Befund |
| Text enthält das Muster | Literal `"time"` in der Domain | ein Befund, Exit 1 |
| | Literal `"time.Now"`, `uptime.Now()`, `time.Nowhere()` ohne Import von `time` | je ein Befund, Exit 1 |

Fälle ohne Ortsangabe liefen in Ports und Use Case mit gleichem Ausgang. „Jede
Schreibweise“ und „jeder Text“ sind aus dem Verhalten an diesen Fällen
**hergeleitet**.

## 3. Übergabe

Implementer oder Planner setzt den Text aus §1 vor der Closure ein und zieht ihn im
Slice-Plan nach. F-1 und F-2 sind damit beantwortet.
