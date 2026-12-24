# ADR-0164: Paket-Pin ohne Revision statt Sensor; Hebe-Anlass der Digest-Pins ist der Server-Release

**Status:** Accepted — Supersedes [`ADR-0146`](0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(nur der Absatz „Frage (d) — Alarmmüdigkeit bleibt Beobachtung“ in §Entscheidung,
ohne dessen erledigte Einführungs-Reihenfolge, und §Re-Evaluierungs-Trigger; die
Fragen (a) bis (c), die Festlegungen 1 bis 6 und das akzeptierte Negativ in
§Konsequenzen bleiben in Kraft)

**Datum:** 2026-12-24

**Autor:** pt9912 (Architect-Rolle, Modul 8; anderer Kontext als der Planner-Lauf, der die Trigger-Frage in `slice-go-1-27-5-digest-und-protobuf-dev` §7 vorgelegt hat)

**Bezug:** [`ADR-0146`](0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md) (P10) · [`ADR-0051`](0051-cicd-pipeline-github-actions.md) Entscheidung 6 (CVE-Scan, advisory), 7 (Pin-Freshness) und 9 (Dependabot ohne `docker`) · [`ADR-0084`](0084-sync-gate-fuer-generierte-artefakte.md) (`make generated-sync`, gepinnter Generator) · [`ADR-0083`](0083-herkunft-von-aussagen-in-traegern.md) · `AGENTS.md` §3.5, §3.12 · `BEO-PGC/pin-ohne-inventar-eintrag-driftet-unsichtbar`, `BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit`

**Schärft:** — (Prozess-ADR ohne Spec-Stratum, wie `ADR-0146`)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md`
§Ziel-Form: ADR (MADR).

---

## Kontext

Vorgelegt sind beide Hälften des Re-Evaluierungs-Triggers von `ADR-0146`. Alle
Werte ohne anderen Vermerk sind **gemessen** am 2026-12-24, Baum `a081ed6f`.

### Zweite Hälfte („ein Pin …, den die Muster-Form nicht trifft und der real driftet“): nicht eingetreten

1. **`protobuf-dev=31.1-r1` ist nicht gedriftet.** Im alten Basis-Image (Alpine
   3.24.2, Digest vor `7fff4945`) nennt `apk policy protobuf-dev` weiterhin
   allein `31.1-r1`, und `apk add --simulate` endet mit Exit 0. Unbeziehbar
   wurde die Revision durch die **eigene** Hebung des Basis-Images auf Alpine
   3.25, dessen Zweig nur `31.1-r4` führt. Den Drift des Basis-Images meldete
   P10 seit dem Nachtlauf vom 2026-10-09.
2. **Ein nächtlicher Sensor hätte nichts gemeldet.** Fragte er den Pin im
   gepinnten Basis-Image ab, stand dort jede Nacht dieselbe Revision
   (*hergeleitet* aus 1: der Index führt sie noch heute, ihr Baudatum ist der
   2025-10-02).
3. **Innerhalb eines Alpine-Zweigs verschwinden Revisionen aber real.** Der
   `main`-Index (x86_64) von v3.24 und v3.25 führt je Paketname genau eine Version (0
   doppelte Namen). Von den im alten Image installierten Paketrevisionen sind
   12 im Zweig v3.24 nicht mehr als Datei beziehbar, im neuen Image 3 im Zweig
   v3.25 (`busybox`, `busybox-binsh`, `ssl_client`). `protobuf-dev` kann das
   ebenso treffen.
4. **Der Ausfall ist laut.** Mit `protobuf-dev=31.1-r1` auf dem neuen Image
   endet `make generated-sync` mit Exit 2 und `unable to select packages`
   (Kopie des Baums, eigener Image-Tag). Das Ziel gehört zu `make gates`; auf
   einem Rechner mit warmem Layer-Cache erscheint der Ausfall erst beim
   nächsten kalten Bau.

**Welche Versions-Pins ohne Digest es gibt** (`git grep` über den Baum ohne
`docs/` und `.harness/`):

| Form | Fundorte | Verhalten beim Veralten |
|---|---|---|
| `apk` mit exakter Revision | genau einer: `protobuf-dev` im `Dockerfile`, Stufe `proto`; kein `apt` mit `=` | bricht laut (4) |
| `apk` ohne Version | `bash` (`Dockerfile`), `curl`/`jq` (`tools/harness/`) | kein Pin |
| `go install …@v…` | `protoc-gen-go@v1.36.12`, `protoc-gen-go-grpc@v1.6.2` | bleibt still alt; beide sind der neueste Stand (`go list -m …@latest`) |
| `go.mod`, `uses:`-Zeilen | Dependabot liest beide | gemeldet |
| NuGet-, Gradle- und Wrapper-Versionen in `sdks/`, `examples/`, `tools/harness/sdk-kompat/` | exakte Versionen, Wrapper mit `distributionSha256Sum` | bleiben still alt (*hergeleitet*: diese Registries behalten veröffentlichte Versionen) |
| `pyproject.toml` | Untergrenzen (`>=`) | kein Pin |

„Still alt“ ist kein Drift: unter demselben Namen liefert die Registry denselben
Inhalt. Dass es eine neuere Version gibt, ist nach Festlegung 6 von `ADR-0146`
nicht Gegenstand von P10.

### Erste Hälfte („P10 in vier aufeinanderfolgenden Nachtläufen rot, ohne dass ein Hebe-Slice folgt“): eingetreten

5. **78 planmäßige Nachtläufe in Folge rot**, 2026-10-06 bis 2026-12-23, jeder
   mit mindestens 2 `DRIFT` aus P10 (`gh run list --workflow
   upstream-drift.yml`, je Lauf die Zeile `pin-stale-all: …`). Ab 2026-10-23
   sind es 13 von 17 Referenzen, in zwei Läufen verdecken `UNBESTIMMT` einen
   Teil davon. In der Zeit gehoben: `a-check` am 2026-10-10, die zwei
   Go-Images am 2026-12-23.
6. **Null Drift hielt einen Tag.** Am 2026-10-05 stand P10 auf 17 `OK`, am
   2026-10-06 auf 2 `DRIFT`, neun Tage später auf 9. Tags wie `python:3.14-slim`
   werden laufend neu gebaut (*hergeleitet*); Rot ist der Normalzustand von P10, nicht die
   Ausnahme.
7. **Die Ursache war fehlende Arbeit am Repo, kein überlesener Alarm.** Zwischen
   2026-10-11 und 2026-12-22 trägt es keinen Commit außer denen von
   Dependabot (`git log --all`).
8. **Die Gefahr meldete ein anderer Leser.** `image-scan` wechselte am
   2026-10-09 auf rot, in derselben Nacht wie der Drift von
   `golang:1.27-alpine`, und wurde mit v0.7.1 am 2026-12-23 grün. Dass dieselbe
   Go-Version Ursache beider war, ist *hergeleitet*.

## Entscheidung

**1. Kein Sensor für Paket-Pins; der eine Pin nennt die Version statt der
Revision.** Ein `apk`-Paket wird mit `=~<Version>` gepinnt, nicht mit
`=<Version>-r<N>`: im `Dockerfile` steht `"protobuf-dev=~31.1"`. Die Revision ist
der Neubau derselben Upstream-Version und wechselt mit dem Alpine-Zweig; dass das
Erzeugnis gleich bleibt, prüft `make generated-sync` Byte für Byte. Die Pinnung
des Generators nach `ADR-0084` bleibt damit gewahrt: ihre §Entscheidung verlangt
den gepinnten Generator und nennt keine Revision. Wechselt ein Alpine-Zweig die
Upstream-Version, bricht der Bau laut; das ist gewollt, weil sich dann das
Erzeugnis ändern kann. Das akzeptierte Negativ von `ADR-0146` (ein Pin ohne
Digest liegt außerhalb von P10) ist bestätigt.

**2. Ein roter P10 ist der erwartete Zustand und setzt keine Frist.** Der
Hebe-Anlass ist der Server-Release: Vor dem Tag läuft `make image-stale` über
die Basis-Images, die in das ausgelieferte Image eingehen. Eine Zeile `DRIFT`
wird vor dem Tag gehoben; ist das nicht möglich, nennt der Release-Commit den
Grund. Eine Zeile `MAJOR-DRIFT` ist kein Hindernis, `UNBESTIMMT` heißt
wiederholen. Alle übrigen Referenzen (Test-, Werkzeug-, SDK- und Beispiel-Images)
werden gesammelt gehoben, wenn ohnehin an Pins gearbeitet wird. Zwischen
Releases ist `image-scan` der Leser für die Gefahr. P10 bleibt advisory und ohne
Alarm-Mechanismus.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts ändern, `ADR-0146` bestätigen | kein Aufwand | `=31.1-r4` kann `make gates` ohne eigene Änderung brechen (Kontext 3); der Trigger der ersten Hälfte schlägt nach jeder Hebung binnen Tagen wieder an (Kontext 6) |
| B — Sensor P11 für Paket-Pins | meldet eine verschwundene Revision vor dem nächsten kalten Bau | Skript, Tabellentest, Target und Vertrag für einen einzigen Pin; hätte den Anlass nicht gemeldet (Kontext 2); meldet, was der Bau ohnehin laut sagt |
| C — `protobuf-dev` ganz ohne Version | bricht nie | ein Zweigwechsel bewegt die `protoc`-Version unbemerkt bis zum Byte-Vergleich; widerspricht der Pinnung aus `ADR-0084` |
| D — Dependabot-Ökosystem `docker` | hebt selbsttätig | kehrt `ADR-0051` Entscheidung 9 um; liest weder `Makefile`-Variablen noch Shell-Defaults (*hergeleitet* aus dem Kommentar in `.github/dependabot.yml`) |
| E — P10 blockierend oder mit Frist | erzwingt Hebungen | nach einem Tag wieder rot (Kontext 6); in einer Arbeitspause wirkungslos (Kontext 7) |
| **F — `=~<Version>` und Release als Hebe-Anlass (gewählt)** | eine Zeile im `Dockerfile`, eine Anweisung in `docs/maintainer/releasing.md`; nimmt dem Paket-Pin den Bruchgrund | die Revision ist nicht mehr festgeschrieben; Pins außerhalb des ausgelieferten Images dürfen lange alt sein |

## Konsequenzen

- Positiv: Ein Neubau des Pakets und ein Zweigwechsel mit gleicher
  Upstream-Version brechen den Bau nicht mehr; kein neues Werkzeug.
- Positiv: Der rote Nachtlauf hat eine definierte Lesung und einen Zeitpunkt, an
  dem jemand ohnehin arbeitet.
- Negativ: Zwei Bauten derselben Quelle können verschiedene Revisionen von
  `protobuf-dev` installieren. Akzeptiert: die Stufe `proto` geht nicht in das
  ausgelieferte Image ein, und das Erzeugnis wird verglichen.
- Negativ: Versionen in den SDK- und Beispiel-Manifesten altern ohne Leser.
  Akzeptiert: sie driften nicht (Kontext, Tabelle), und ein Update ist eine
  Produktentscheidung.
- Folgepflicht, in einem ohnehin geplanten Hebe-Slice: die `Dockerfile`-Zeile,
  der Satz in `harness/sensors/generated-sync.md` §Sperren, der die Revision
  nennt, und die Anweisung aus Entscheidung 2 in `docs/maintainer/releasing.md`
  §3. Kein eigener Slice.

## Fitness Function (falls maschinell prüfbar)

Erprobt am 2026-12-24 je an einer Kopie des Baums, an der einen Fundstelle im
`Dockerfile`, Bau mit eigenem Image-Tag; Instanz ist jeweils der reale Lauf von
`make generated-sync`.

| Tooling | Regel | Make-Target |
|---|---|---|
| `Dockerfile`-Stufe `proto` mit `"protobuf-dev=~31.1"`, Basis Alpine 3.25 | Erzeugnis byte-gleich: Exit 0 (grün gesehen) | `make generated-sync` |
| dieselbe Zeile, Basis auf den Digest mit Alpine 3.24 zurückgesetzt | dieselbe Zeile trägt beide Zweige: Exit 0 (grün gesehen) | `make generated-sync` |
| Mutation: `protobuf-dev=31.1-r1` auf Alpine 3.25 | nicht beziehbare Version bricht: Exit 2 (rot gesehen) | `make generated-sync` |
| `tools/harness/image-stale.sh` | keine Zeile `DRIFT` vor dem Release-Tag; am Baum `a081ed6f` zwei Zeilen `OK`, Exit 0. Dass vor dem Tag gelesen wird, prüft kein Sensor | `make image-stale` |

## Re-Evaluierungs-Trigger

- Ein Server-Release ist veröffentlicht, dessen `Dockerfile`-Basis zum
  Tag-Zeitpunkt als `DRIFT` gemeldet war, ohne dass der Release-Commit den Grund
  nennt.
- Ein Pin liefert unter **unverändertem** Namen anderen Inhalt, und P10 sieht
  ihn nicht (etwa ein Digest, der erst zur Laufzeit zusammengesetzt wird). Eine
  nicht mehr beziehbare oder überholte Version ist dieser Fall nicht.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-24 | Accepted | Architect-Zug zum Trigger-Audit aus `slice-go-1-27-5-digest-und-protobuf-dev` §7 |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
