# Architect-Verdikt — Korrektur des Textes für `harness/sensors/a-check.md` §Grenze Punkt 3

**Datum:** 2026-12-24 · **Stand:** `6acbb357` · **Rolle:** Architect (Modul 8) ·
**Rolleninhaber:** pt9912 (Architect-Agent im Auftrag) · **Anlass:** Der
Implementer von `slice-acheck-wanduhr-verbot` hat angehalten, weil seine Probe dem
vorgegebenen Text widerspricht.

**Bezug:** [`ADR-0165`](../plan/adr/0165-wanduhr-verbot-maschinell-ueber-a-check.md) ·
[Verdikt mit dem vorigen Text](architect-verdict-acheck-v0-26-0-zeit-regel-und-regelnamen.md).

**Verdikt: Der Implementer hat recht, der Text war falsch.** Er stellte Rohstring
und `;` für jeden Import gleich. `time` hinter `;` wird in der Domain aber
gemeldet, weil das Wanduhr-Verbot Text sucht und keine Import-Symbole. Der Text
unten ersetzt Punkt 3 des vorigen Verdikts; dessen übrige Texte gelten weiter.
`ADR-0165` bleibt unberührt: Sie behauptet nichts über `;`.

## 1. Ersatztext für Punkt 3, vollständig

```text
3. **Import-Ebene und Text, nur Go** — nicht gemeldet werden: ein Import
   eines Treibers oder Frameworks (etwa `pgx`) in Domain, Ports oder Use
   Cases; Importe zwischen Adaptern derselben Seite; ein Driven Adapter, der
   einen Inbound Port importiert; ein Import von `internal/bootstrap`; ein
   Import einer anderen Schicht in Rohstring-Form oder hinter `;`; in der
   Domain ein Import von `time` in Rohstring-Form; in Ports und Use Cases ein
   Wanduhr-Aufruf über einen Alias oder Punkt-Import von `time`. Diese Fälle
   bleiben Review-Prüfpflicht. Umgekehrt meldet das Wanduhr-Verbot auch
   Zeichenketten-Literale: `"time"` in der Domain, `time.Now`, `time.Since`
   und `time.Until` in Ports und Use Cases.
```

## 2. Entscheidungen

- **Punkt-Import von `time`:** als Grenze genannt, nicht verboten. Er ist
  derselbe Umweg wie der Alias, den `ADR-0165` annimmt; ihr
  Re-Evaluierungs-Trigger („Alias oder anderer Weg“) deckt ihn. Ein weiteres
  Muster änderte die Konfiguration aus Entscheidung 2 der ADR.
- **Zeichenketten-Literal:** Der Fehlalarm gilt in allen drei Schichten und steht
  jetzt so im Text. Im Bestand gibt es keinen (null Befunde).
- **Rohstring-Import von `time` in Ports und Use Cases:** kein Eintrag. Der Import
  ist dort erlaubt, und der Aufruf wird gemeldet.
- **Kommentar in `.a-check.yml`:** bleibt. „Ein Alias-Import … in Ports oder Use
  Cases bleibt ungemeldet“ ist wahr und behauptet keine vollständige Liste; die
  führt der Vertrag.

## 3. Messung

a-check v0.26.0 (`dee4e097…`), Kopie von `6acbb357` mit dem Block aus `ADR-0165`;
je Fall eine eingebaute Datei. Schichten: `domain/model`, `port/outbound`,
`port/inbound`, `usecase/capture`, `driving/http`, `driven/natsstream`.

| Form | Ort | Ergebnis |
|---|---|---|
| Bestand | — | `gesamt: 0 Befund(e)`, Exit 0 |
| Import der anderen Adapter-Seite bzw. eines Adapters hinter `;` im Block | alle außer `port/inbound` | kein Befund |
| dasselbe einzeilig (`import ("fmt"; …)`) | alle außer `port/inbound`, `natsstream` | kein Befund |
| dasselbe als Rohstring | alle außer `port/inbound` | kein Befund |
| dasselbe **vor** dem `;` | Domain, `port/outbound`, Use Case, `http` | je ein Befund, Exit 1 |
| `time` hinter `;`, Punkt-Import von `time`, Literal `"time"` | Domain | je ein Befund, Exit 1 |
| `time` als Rohstring | Domain | kein Befund |
| `time.Now()` bei `time` hinter `;` oder als Rohstring; `time.Now` als Wert | beide Ports, Use Case | je ein Befund, Exit 1 |
| Aufruf über Alias oder Punkt-Import | beide Ports, Use Case | kein Befund |
| Literal mit `time.Now`, `time.Since`, `time.Until` | beide Ports, Use Case | je ein Befund, Exit 1 |
| `time.Now()` im Kommentar | beide Ports, Use Case | kein Befund |

Die ersten vier Punkte des Textes (Treiber, Adapter derselben Seite, Driven
Adapter auf Inbound Port, `internal/bootstrap`) sind aus der Probe des
Implementers **übernommen** (Protokoll gelesen: je Exit 0, `gesamt: 0 Befund(e)`).

## 4. Übergabe

Der Implementer setzt den Text aus §1 ein. Der Slice-Plan führt den vorigen Text;
der Planner zieht ihn nach oder verweist auf dieses Verdikt.
