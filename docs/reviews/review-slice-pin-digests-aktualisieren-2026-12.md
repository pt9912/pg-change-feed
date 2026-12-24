# Review-Report: slice-pin-digests-aktualisieren-2026-12 — 2026-12-24

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules.

**Gegenstand:** `slice-pin-digests-aktualisieren-2026-12`, Diff
`64e24f50..44bd8b38` (8 Commits, lokal, nicht gepusht).

**Skill:** `.harness/skills/reviewer.md` @ `44bd8b38` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-24

> **Zitier-Form.** Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein
> `pfad`-Feld auf den **geprüften Gegenstand** zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Slice-Plan `slice-pin-digests-aktualisieren-2026-12`
- [`ADR-0164`](../plan/adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md),
  [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md);
  Trigger-Abschnitte von
  [`ADR-0129`](../plan/adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md) und
  [`ADR-0155`](../plan/adr/0155-per-001-zusatzlatenz-relativ-zur-festschreib-latenz.md)
- [`LH-QA-POR-001`](../../spec/lastenheft.md), [`LH-QA-POR-003`](../../spec/lastenheft.md)
- `AGENTS.md` §3
- Lauf-Protokolle des Implementers (`runs.txt`, `<Name>.log`, `<Name>.ec`) und
  die Meldung seiner Abweichungen, übermittelt vom Auftraggeber

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Kopfkommentar nennt den PostgreSQL-17-Pin weiter als „ermittelt 2026-10-03“, der Kommentar am Pin derselben Datei „real ermittelt 2026-12-24“. Wer den Kopf liest, hält den neuen Digest für den Stand vom Oktober. Das Suchmuster `real ermittelt 2026-10-03` trifft die Kopfzeile nicht; der Plan nennt den Nachzug der Stand-Angaben deshalb zu Unrecht vollständig. | `AGENTS.md` §3.13 | `.github/workflows/e2e.yml` · „`ermittelt 2026-10-03) — Pin-Hebung = bewusster`“ (Zeile 51) gegen Zeile 78; Slice-Plan §3 · „die drei Stand-Angaben daneben“ | nein — `git grep -n 'ermittelt 2026-10-03' -- .github` druckt eine Zeile; `make suchlauf-nachmessen` bleibt grün | Nachzug widerspricht dem Nachbarn im selben Träger |
| F-2 | LOW | Die Belegtabelle nennt für `make generated-sync` „drei Zeilen `geprueft: gen/…`“; das Protokoll des Laufs und das von `make gates` drucken je vier. | `AGENTS.md` §3.12 Instanz A | Slice-Plan §7 · „drei Zeilen `geprueft: gen/…`“ | nein — `grep -c geprueft` am Protokoll | Zahl im Träger driftet gegen die Messung |
| F-3 | LOW | Liefer-Punkt 2 ist abgehakt mit „Jeder Lauf … endet am Stand der Hebung“, `make test-sdk-csharp-integration` lief aber vor dem NATS-Commit an NATS 2.15.0. §7 nennt das in der Tabellenzeile offen; die DoD-Zeile und der Absatz „Abweichungen“ tragen es nicht. | `AGENTS.md` §3.12 Instanz B | Slice-Plan §2 · „endet am Stand der Hebung mit Exit 0“ | ja — Wiederholung des Laufs am Stand `44bd8b38` | Beleg-Lauf an einem anderen Stand als behauptet |
| F-4 | LOW | Zwei Bauten liefen als direktes `docker build` statt über ein `make`-Ziel (Stufe `proto` ohne Cache; Python-SDK am alten Digest). §7 zeigt den ersten Befehl in der Tabelle, führt ihn aber nicht als Abweichung; der zweite steht ohne Befehl da („am alten Digest gebaut dieselbe Zahl“). Kein Host-Werkzeug, keine Installation; `:dev` und `harness/image-hash.txt` sind nicht berührt (Protokolle: Tags `pg-change-feed:proto-sync` und `pg-change-feed-vergleich:python-alt`). | `AGENTS.md` §3.1 | Slice-Plan §7 · „`docker build --no-cache-filter proto,proto-export`“ | nein | Bau am `make`-Ziel vorbei |
| F-5 | INFO | Der Plan nennt in §3 `make example-run-csharp SURFACE=http` und die Kotlin-Form ohne `ARGS`; der Aufruf endet mit Exit 2 („`--source und --publication sind Pflicht`“). Der Implementer hat die Form aus `examples/README.md` gefahren und das in §7 benannt; die Zeile in §3 steht unverändert. Plan-Defekt, Adresse Planner. | Maintainability | Slice-Plan §3 · „`make example-run-csharp SURFACE=http`“ | nein | Plan nennt nicht lauffähigen Befehl |
| F-6 | INFO | Nach HTTP 429 wurden Registry-Abfragen öfter wiederholt, als der Auftrag erlaubte (**übernommen** vom Auftraggeber; die Grenze steht in keinem Repo-Artefakt). Die Protokolle zeigen 429 um 05:31 und 05:38 und Erfolg ab 06:07. Kein Fall von `AGENTS.md` §3.15: ein Abruflimit ist keine Verweigerung der Berechtigungsschicht, und der Bezugsweg blieb derselbe. §7 nennt das 429, nicht die Überschreitung. | Maintainability | Slice-Plan §7 · „Docker Hub antwortete zunächst mit `429 Too Many Requests`“ | nein | Auftragsgrenze überschritten, gemeldet |
| F-7 | INFO | Der Bench-Lauf lief unter fremder Last; §7 sagt es. Er belegt, dass `pg_test_fsync` im neuen Image vorhanden ist und die Schwelle hält (Verhältnis 0,925, Grenze 1,5), nicht einen Vergleich der Latenz zwischen 18.6 und 18.7. Kein Trigger von [`ADR-0155`](../plan/adr/0155-per-001-zusatzlatenz-relativ-zur-festschreib-latenz.md) ist berührt (Verhältnis zwischen 0,5 und 1,5). | [`ADR-0155`](../plan/adr/0155-per-001-zusatzlatenz-relativ-zur-festschreib-latenz.md) | Slice-Plan §7 · „`t_sync 3.275 ms`“ | nein | Messung unter fremder Last |

**Einstufung.** F-2 fällt dem Wortlaut nach unter den HIGH-Punkt „Zahl im
Träger … gegen die Messung driftend“. Ein Versagen lässt sich daran nicht
erzählen: die Aussage der Zeile (Exit 0, keine Änderung unter `gen/`) stimmt,
und alle vier Dateien sind verglichen. Der Skill verlangt für HIGH und MEDIUM
ein Versagens-Szenario, deshalb LOW.

**Zu den fünf gemeldeten Abweichungen:** Abruflimit F-6 · Aufruf ohne `ARGS`
F-5 · C#-Integration an NATS 2.15.0 F-3 · direkter `docker build` F-4 · Bench
unter Last F-7. Keine davon blockiert.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Digests an allen Fundstellen | geprüft, ohne Befund: 35 Zeilen mit neuen, 0 mit alten Digests (eigener Lauf von `make suchlauf-nachmessen`, Exit 0, 29 Zeilen stimmen); alle neun 64-stelligen Werte gleich den Werten in Plan §3, jede Kopie desselben Pins gleich |
| Digest gegen Registry | geprüft am Protokoll, ohne Befund: `make pin-stale-all` um 06:56 druckt für die neun `OK`, Drift nur `d-migrate` und `a-check`; nicht erneut abgefragt (Abruflimit) |
| Versionen am Image | geprüft, ohne Befund: selbst gelesen mit `docker run --network none` — PostgreSQL 17.12 und 18.7, NATS 2.15.4, .NET SDK 10.0.405, Runtime 10.0.16, Temurin JDK und JRE 21.0.13.1+2, Python 3.14.11, Trivy 0.77.0 |
| Kommentare an `Makefile`, `sdks/`, `examples/`, `compose.yaml`, `tools/` | geprüft, ohne Befund: Digest- und Versionsangaben nachgezogen; `.github/workflows/e2e.yml` siehe F-1 |
| Drei Stellen aus [`ADR-0164`](../plan/adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md) | geprüft, ohne Befund: `Dockerfile` trägt `"protobuf-dev=~31.1"` mit Anführungszeichen; `harness/sensors/generated-sync.md` §Sperren nennt dieselbe Version; der Absatz in `docs/maintainer/releasing.md` §3 ist zeichengleich mit der Vorgabe (Vergleich ohne Zeilenumbrüche), steht vor dem Tag-Befehl, Version und Historie 1.16 sind gesetzt; die drei Ausgangswörter druckt `tools/harness/image-stale.sh` |
| Commit-Schnitt und Messages | geprüft, ohne Befund: sechs Pin-Gruppen und der Folgepflicht-Commit je einzeln, Messages mit den verlangten Kennungen, keine Struktur-ID, Plan-Änderung getrennt |
| Test-Stufen der Bau-Ziele | geprüft, ohne Befund: in `make sdk-pack-csharp`, `make examples-csharp`, `make sdk-pack-kotlin`, `make examples-kotlin`, `make sdk-pack-python` lief der erste Test-Schritt am neuen Digest real (254; 54, 25, 9, 61, 20; `:test` ohne Cache-Marke; 252); Cache-Treffer betreffen nur die Folgestufen derselben Läufe. Die `apk`-Zeile lief real (`protobuf-dev (31.1-r4)`) |
| Übrige Zeilen der Belegtabelle | geprüft, ohne Befund außer F-2: Exit-Dateien und gedruckte Zeilen stimmen; die Änderungszeiten der Dateien passen dazu, dass NATS-, Demo-, Kotlin- und Python-Läufe nach der jeweiligen Hebung liefen |
| Trigger „Wechsel eines Pins“ ([`ADR-0129`](../plan/adr/0129-capture-quellseite-keepalive-test-an-beiden-pins.md)) | geprüft, ohne Befund: Keepalive-Test an 17.12 und 18.7 `PASS` |
| Gates, Schwellen, Suppression (`AGENTS.md` §3.2, §3.6) | geprüft, ohne Befund: keine Schwelle, kein Test geändert |
| `spec/`, `docs/plan/adr/`, `docs/user/` | geprüft, ohne Befund: nicht im Diff; die 33 Messangaben zu PostgreSQL bleiben nach Plan §1 stehen |
| Host-Werkzeuge an Repo-Dateien | geprüft, soweit sichtbar, ohne Befund: keine Formatspur im Diff; ein Schreibweg hinterlässt keine Signatur |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Nachzug widerspricht dem Nachbarn im selben
Träger · Zahl im Träger driftet gegen die Messung · Beleg-Lauf an einem anderen
Stand als behauptet · Bau am `make`-Ziel vorbei · Plan nennt nicht lauffähigen
Befehl · Auftragsgrenze überschritten, gemeldet · Messung unter fremder Last

## Verdikt

**Merge-blockierend:** ja — F-1 (MEDIUM). Die Pins selbst sind korrekt und
vollständig gehoben; offen ist eine Stand-Angabe im Kopfkommentar samt dem
Suchlauf, der sie nicht trifft.

**Übergabe:** Fixrunde am Implementer für F-1 bis F-4; F-5 an den Planner. Die
DoD-Zeile „Review durchgeführt“ bleibt deshalb offen. Die Finding-Klassen gehen
in die Slice-Closure §7. DoD- und Spec-Konformität prüft der Verifier.
