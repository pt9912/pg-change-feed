# Review-Report: slice-go-1-27-5-digest-und-protobuf-dev — 2026-12-23

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (nicht gegen die DoD; die prüft der Verifier)

**Gegenstand:** Diff `66993a09..7cf1d0ab` (3 Commits, nicht gepusht): `7fff4945` (Alpine-Digest, `protobuf-dev`, Sensor-Vertrag), `2e90eca3` (Race-Image samt Kommentar), `7cf1d0ab` (Suchlauf, Belege, Liefer-Haken im Plan).

**Skill:** `.harness/skills/reviewer.md` @ 7cf1d0ab
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-23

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

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- Slice-Plan `slice-go-1-27-5-digest-und-protobuf-dev` (Stand `7cf1d0ab`)
- [`ADR-0051`](../plan/adr/0051-cicd-pipeline-github-actions.md) Entscheidung 6 und 7, [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md) (Index-Digest als Pin-Form), [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md) (gepinnter Generator), [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md)
- [`LH-QA-POR-001`](../../spec/lastenheft.md), [`LH-QA-POR-003`](../../spec/lastenheft.md) (Scope laut Plan)
- `AGENTS.md` §3 (Hard Rules)

**Eigene Messungen** (2026-12-23, Arbeitsbaum sauber am Stand `7cf1d0ab`; Exit-Code je Lauf direkt gelesen):

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `docker buildx imagetools inspect golang:1.27-alpine` | 0 | `application/vnd.oci.image.index.v1+json`, `sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa` |
| `docker buildx imagetools inspect golang:1.27` | 0 | `application/vnd.oci.image.index.v1+json`, `sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a` |
| `make image-stale` · `make pin-stale-race` | 0 · 0 | je `OK` für beide Go-Images |
| `make pin-stale-all` | 2 | `OK Dockerfile:27 +8 weitere (golang:1.27-alpine)`, `OK Makefile:218 (golang:1.27)`; `17 Referenzen — 6 OK, 11 DRIFT` (die 11 schließt der Plan in §1 aus) |
| `go version` in beiden Images | 0 | `go version go1.27.5 linux/amd64`; Alpine `3.25.1` |
| `apk policy protobuf-dev` im Alpine-Image | 0 | nur `31.1-r4` aus `v3.25/main` |
| `apk add protobuf-dev=31.1-r1` im Alpine-Image | 1 | `unable to select packages` |
| `docker build --no-cache --target proto` | 0 | `Installing protobuf-dev (31.1-r4)`, `#9 DONE 19.9s` |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `15 Zeilen stimmen` |
| `make test` | 0 | 55 Zeilen `ok`, 0 Zeilen `FAIL` |
| `make gates` | 0 | `Coverage 84.20% erfüllt Schwelle 80%`; `generated-sync: OK` |
| Bau aus `Dockerfile` unter eigenem Tag | 0 | Layer-Liste gleich der von `ghcr.io/pt9912/pg-change-feed:dev` (`sha256:e08afce2…`) |
| Bau aus `examples/Dockerfile` unter eigenem Tag | 0 | aus dem Layer-Cache |
| Trivy 0.75.0 gegen das `docker save`-Archiv von `:dev` (CRITICAL/HIGH, `--exit-code 1`) | 0 | `debian` 0, `gobinary` 0; Paketliste: `stdlib` `v1.27.5` |
| `make image-cve` (veröffentlichtes `:latest`) | 2 | `Total: 13 (HIGH: 13, CRITICAL: 0)`: 9 `stdlib` `v1.27.1`, 3 `golang.org/x/net`, 1 `klauspost/compress` |

**Nicht wiederholt:** `make test-store`, `make test-replication`, `make test-notify`. Grund: der Diff ändert keinen Go-Quelltext und kein Testskript außer dem Digest-Default, und der gemessene Digest, `make test` und `make gates` tragen die Toolchain. Gelesen sind die Lauf-Protokolle des Implementers (**übernommen**): je Exit 0, 0 Zeilen `FAIL`, `DB-Adapter-Coverage: 82.70% (gedeckt 956 von 1156 Statements; …)`, `ok` für `natsnotify` und `natsstream`. Ebenfalls nicht gelaufen: `make test-integration` und PostgreSQL 17 (Risiko im Plan §6 geführt).

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | §7 schreibt die Deckung der vier Funde außerhalb der stdlib den PRs #16, #17 und #18 zu, §1 desselben Plans nur #16 und #17. Gemessen an `go.mod`: `dd6050ef` (#16) hebt `klauspost/compress`, `b08bf54b` (#17) hebt `golang.org/x/net`, `da9ff214` (#18) hebt keines von beiden. | `AGENTS.md` §3.12 Instanz B | Slice-Plan §7 · „die Funde außerhalb der stdlib deckt der Stand der PRs“ | nein — `git show <Commit> -- go.mod` zeigt es, kein Gate | Nachzug widerspricht Nachbar im selben Träger |
| F-2 | INFO | Der Satz nennt jetzt `protobuf-dev=31.1-r4`; die Messung direkt dahinter („Gemessen in diesem Zug“, `#9 DONE 8.5s`) stammt aus dem Bau mit `31.1-r1` und nennt weder Stand noch Revision. Ihre Aussage (erster Bau mit Netz, danach Layer-Cache) gilt weiter; der fehlende Lauf-Anker bestand schon vor dem Diff. | [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md) | `harness/sensors/generated-sync.md` · „Gemessen in diesem Zug: der erste Lauf mit neuem Tag“ | nein | Messung ohne Lauf-Anker neben gehobenem Wert |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Digests in `Dockerfile`, `Makefile`, `examples/Dockerfile`, sechs Skripten unter `tools/harness/` | geprüft, ohne Befund — beide Werte sind die Index-Digests der Registry ([`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)), neun plus eine Fundstelle, Tags unverändert |
| Träger-Nachzug (`AGENTS.md` §3.13) | geprüft, ohne Befund — eigener, weiterer Suchlauf (`1.27.<n>`, `31.1-r`, `Alpine 3.2x`, beide Digest-Präfixe) findet außer [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md) §Kontext (2) keinen Träger der alten Werte; `spec/`, `docs/user/` und `.github/` ohne Treffer. Die Parent-Zahlen gelten auch an der Diff-Basis `66993a09` (14, 9, 1, 3, 0) |
| `protobuf-dev` und Erzeugnis unter `gen/` | geprüft, ohne Befund — Revision beziehbar, Erzeugnis byte-gleich, `git diff 66993a09 7cf1d0ab -- gen` leer; [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md) verlangt den gepinnten Generator, keine Version |
| Kommentar über `TOOLCHAIN_RACE_IMAGE` | geprüft, ohne Befund — `go1.27.5` in beiden Images gemessen |
| `tools/harness/lib-github-api.sh` mit Alpine 3.25 | geprüft, ohne Befund — `make pin-stale-baseline` holt darüber die Release-Angabe (`neuester Release v7.2.0`; Exit 2 wegen der im Plan ausgeschlossenen Drift) |
| `tools/harness/ci-matrix-abdeckung.sh` mit Alpine 3.25 | nur gelesen, nicht gefahren — der Lauf schreibt ein Nutzerdokument |
| Zahlen und Belegzeilen in §3 und §7 des Plans | geprüft, ohne Befund außer F-1 — die nachgemessenen stimmen; die drei langen Testläufe gegen die Protokolle gelesen |
| Commits und Messages | geprüft, ohne Befund — Schnitt wie im Plan, alle nennen [`ADR-0051`](../plan/adr/0051-cicd-pipeline-github-actions.md), keine Struktur-Kennung im Betreff |
| Gate-Lockerung, Suppression, Docker-only | geprüft, ohne Befund — der Diff berührt nur Pin-Zeilen, einen Kommentar, einen Sensor-Vertrag und den Plan |
| `spec/`, `docs/plan/adr/`, `docs/user/`, `.github/`, Go-Quelltext | im Diff nicht berührt |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Nachzug widerspricht Nachbar im selben Träger · Messung ohne Lauf-Anker neben gehobenem Wert

## Verdikt

**Merge-blockierend:** nein — keine Fixrunde am Implementer. F-1 ist ein Satz in §7, den der Planner bei der Closure ohnehin bearbeitet; F-2 verlangt keine Aktion.

**DoD-Zeile „Review durchgeführt“:** in diesem Commit nicht nachgezogen, weil der Auftrag Änderungen am geprüften Diff ausschließt und der Plan dazugehört. Der Haken geht mit diesem Report als Beleg an den Planner.

**Übergabe:** F-1 und F-2 gehen an den Planner; die **Finding-Klassen** gehen zusätzlich in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst ist ein **Lauf-Beleg**. DoD-/Spec-Konformität prüft der Verifier separat.
