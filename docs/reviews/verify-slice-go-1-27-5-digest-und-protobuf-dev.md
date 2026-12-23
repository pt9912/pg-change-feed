# Verifikation slice-go-1-27-5-digest-und-protobuf-dev

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-23 · **Stand:** `87a02131`, Diff `66993a09..7cf1d0ab`, nichts gepusht.
**Gegenstand:** Slice-Plan `slice-go-1-27-5-digest-und-protobuf-dev` gegen seine DoD.
**Eingang:** DoD-Bestätigung und Belege des Implementers (Plan §7); Review [`review-slice-go-1-27-5-digest-und-protobuf-dev.md`](review-slice-go-1-27-5-digest-und-protobuf-dev.md) (F-1 LOW, F-2 INFO; nicht merge-blockierend).
**Bezug:** [`ADR-0051`](../plan/adr/0051-cicd-pipeline-github-actions.md), [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md), [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md), [`ADR-0083`](../plan/adr/0083-herkunft-von-aussagen-in-traegern.md); [`LH-QA-POR-001`](../../spec/lastenheft.md), [`LH-QA-POR-003`](../../spec/lastenheft.md).

## Verdikt: BESTANDEN

Beide Liefer-Punkte und der Gate-Punkt sind erfüllt; keine DoD-Verletzung. Offen sind die Post-Push-Läufe `ci` und `e2e` (Closure-Trigger, Plan §5) und die Closure-Pflichten des Planners.

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg (selbst gefahren, soweit nicht anders genannt) |
|---|---|---|
| Liefer-Punkt 1: Hebung und Nachzug | erfüllt | Alle Zeilen der Tabelle in Plan §3 sind im Diff umgesetzt; `make image-stale` und `make pin-stale-race` drucken `OK` für beide Go-Images; der einzige verbliebene Altwert ist `protobuf-dev=31.1-r1` in [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md) §Kontext (2) |
| Liefer-Punkt 2: Belege | erfüllt | Jeder genannte Lauf endet mit Exit 0 (2.); Trivy meldet keinen Fund, auch keinen der stdlib. Eine Einschränkung: statt `make image` lief der gleiche Bau unter eigenem Tag, mit gleichem Binary (3.) |
| `make gates` grün | erfüllt | Implementer und Reviewer je Exit 0 (übernommen); der eigene Lauf am committeten Endstand steht in der Rückmeldung an den Planner, weil er nach diesem Commit läuft |
| Review durchgeführt | Beleg liegt vor, Haken offen | Report in `87a02131`; den Haken setzt der Planner |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | noch offen | Planner-Arbeit |

## 2. Eigene Läufe

Exit-Code je Lauf direkt gesichert, Ausgabe in eine Datei außerhalb des Repos.

| Lauf | Exit | Tragende Zeile |
|---|---|---|
| `make test-store` | 0 | 55 Zeilen `ok`, 0 `FAIL`; `DB-Adapter-Coverage (Teilzahl, nur store-Bestand): 79.08% (gedeckt 620 von 784 Statements; Profil: store)` |
| `make test-replication` (PostgreSQL 18, nach `make test-store`) | 0 | 0 `FAIL`; `DB-Adapter-Coverage: 82.70% (gedeckt 956 von 1156 Statements; Profile gemergt: store,replication)` |
| `make test-notify` | 0 | `ok` für `natsnotify` und `natsstream`, kein übersprungener Test |
| `make test` | 0 | 55 Zeilen `ok`, 0 `FAIL` |
| Bau aus `examples/Dockerfile` (`--no-cache`, eigener Tag) | 0 | `#12 DONE 21.7s` (Kompilier-Schritt, nicht aus dem Cache) |
| Bau der Stufe `proto-export` (`--no-cache`, eigener Tag) | 0 | `(122/122) Installing protobuf-dev (31.1-r4)` |
| `make generated-sync` (danach, gleicher eigener Tag) | 0 | `generated-sync: OK — das committete Erzeugnis ist byte-gleich der Ausgabe des gepinnten Generators (Stufe proto-export)` |
| Bau aus `Dockerfile` (`--no-cache`, eigener Tag) | 0 | `#14 DONE 20.3s` |
| Trivy (`TRIVY_IMAGE` aus dem `Makefile`, CRITICAL/HIGH, `--exit-code 1`) gegen das Archiv dieses Baus | 0 | `debian` 0, `gobinary` 0; Paketliste: `stdlib` `v1.27.5`, `klauspost/compress` `v1.20.2`, `golang.org/x/net` `v0.64.0` |
| `make image-cve` (veröffentlichtes `:latest`, Gegenprobe) | 2 | `Total: 13 (HIGH: 13, CRITICAL: 0)`: 9 `stdlib` `v1.27.1`, 3 `golang.org/x/net` `v0.59.0`, 1 `klauspost/compress` `v1.20.0` |
| `make image-stale` | 0 | `OK golang:1.27-alpine == sha256:8a75a689…39fa` |
| `make pin-stale-race` | 0 | `OK TOOLCHAIN_RACE_IMAGE (golang:1.27) == sha256:3e9fdd83…6d1a` |
| `go version` in beiden Images | 0 | `go version go1.27.5 linux/amd64` |
| `make suchlauf-nachmessen PLAN=<Plan>` | 0 | `15 Zeilen stimmen` |
| `make doc-commits RANGE=66993a09..7cf1d0ab` | 0 | `0 Befund(e)` |
| `make doc-immutable RANGE=66993a09..7cf1d0ab` | 0 | `0 Befund(e)`; die Range enthält keinen Form- und keinen Umzugs-Commit, daher ungeteilt |

Die Gegenprobe zeigt, dass der Scan die Funde erkennt, wo sie vorliegen: die 0 am neuen Image ist kein blinder Lauf.

## 3. `make image`

Nicht selbst gefahren, weil das Ziel den gemeinsamen Tag `:dev` und `harness/image-hash.txt` neu schreibt. Ersatzbeleg: das Binary `/pg-change-feed` im `:dev`-Image des Implementers (`sha256:e08afce2…`, gleich dem Inhalt von `harness/image-hash.txt`) und im eigenen Bau ohne Cache haben denselben Hash (`docker cp` als Strom in `sha256sum`: beide `1666a1c0…0f93`). Die Layer-Listen sind bis auf den letzten Layer gleich; dieser trägt das Binary, der Unterschied liegt also nicht in dessen Inhalt.

## 4. ADR-Konformität

- [`ADR-0051`](../plan/adr/0051-cicd-pipeline-github-actions.md) Entscheidung 6 und 7: erfüllt. CVE-Scan und Pin-Freshness bleiben advisory, kein Workflow und kein Gate ist geändert; die Hebung ist ein bewusster Digest-Commit.
- [`ADR-0146`](../plan/adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md) Entscheidung 2: erfüllt. `docker buildx imagetools inspect` druckt für beide Tags `application/vnd.oci.image.index.v1+json` und genau die gepinnten Digests; es sind Index-Digests, keine Einzelplattform-Digests.
- [`ADR-0084`](../plan/adr/0084-sync-gate-fuer-generierte-artefakte.md): erfüllt. Der Generator bleibt exakt gepinnt (`protobuf-dev=31.1-r4`, beide Plugins unverändert), das Erzeugnis ist byte-gleich, `gen/` ist im Diff nicht berührt. Die ADR selbst ist unverändert; ihr Altwert steht im Kontext, nicht in der Entscheidung.

## 5. Plan gegen Code

- Geändert sind elf Dateien: die zehn aus der Tabelle in Plan §3 und der Plan selbst. Keine Fremddatei, kein Go-Quelltext, kein `spec/`, kein `.github/`, kein `go.mod`.
- Commit-Schnitt wie geplant: `7fff4945` trägt Alpine-Digest, `protobuf-dev` und `harness/sensors/generated-sync.md` zusammen, `2e90eca3` nur das Race-Image samt Kommentar.
- Die Abgrenzung in Plan §1 ist eingehalten. #16, #17 und #18 liegen als `dd6050ef`, `b08bf54b` und `da9ff214` vor der Diff-Basis; #12 und #14 sind offen (`gh pr list`).
- Keine Rückführungs-Bedingung aus Plan §4 ist eingetreten.

## 6. Befund F-1 des Reviews: bestätigt, richtiger Satz

Plan §7 schreibt die Deckung der Funde außerhalb der stdlib den PRs #16, #17 und #18 zu. Richtig ist §1. Der Satz in §7 muss lauten:

> Die 0 gilt für das ganze Image; die vier Funde außerhalb der stdlib deckt der Stand der PRs #16 (`klauspost/compress`) und #17 (`golang.org/x/net`), nicht dieser Slice.

Beleg aus `go.mod` (`git show <Commit> -- go.mod`), daneben die von `make image-cve` gedruckte behobene Version:

| PR, Commit | Änderung in `go.mod` | Funde | Behoben ab |
|---|---|---|---|
| #16, `dd6050ef` | `klauspost/compress` `v1.20.0` → `v1.20.2` | 1 | `1.20.2` |
| #17, `b08bf54b` | `golang.org/x/net` `v0.59.0` → `v0.64.0` | 3 | `0.60.0`, `0.62.0`, `0.64.0` |
| #18, `da9ff214` | nur `google.golang.org/grpc` `v1.85.0` → `v1.86.0` | 0 | — |

`go.mod` am Stand des Slice trägt `klauspost/compress v1.20.2` (Zeile 22) und `golang.org/x/net v0.64.0` (Zeile 26). Der Satz über der Beleg-Tabelle in §7 („der Stand trägt die Go-Updates der PRs #16, #17 und #18“) ist richtig und bleibt.

F-2 (INFO) teile ich: die Aussage in `harness/sensors/generated-sync.md` gilt weiter, eine Aktion verlangt sie nicht.

## 7. Offen

- **Post-Push-Läufe `ci` und `e2e`** (beide PostgreSQL-Legs): nicht gelaufen, weil nichts gepusht ist. Vor der Closure zu lesen.
- **Risiko 1 (Plan §6), Integrationslauf und PostgreSQL 17:** offen; `make test-integration` und PostgreSQL 17 sind auch hier nicht gefahren. Träger ist der `e2e`-Lauf.
- **Risiko 2, der Slice allein ist ungemessen:** durch die Läufe in 2. gemessen, am Stand mit #16, #17 und #18, ohne #12 und #14. Der Ausgang *entfallen* ist damit begründbar.
- **Risiko 3, die `apk`-Revision kann erneut verschwinden:** besteht fort. `31.1-r4` war heute beziehbar; keine Achse prüft die Revision vorab. Vorschlag: *weiter offen* ins Register, Zuordnung und Zähler entscheidet der Planner.
- **`image-scan` bleibt rot,** bis ein Server-Release `:latest` ersetzt (Plan §1).
- **Nicht gefahren:** `tools/harness/ci-matrix-abdeckung.sh` mit dem neuen Image, weil der Lauf ein Nutzerdokument schreibt.

## 8. Übergabe

Verifier an Planner: bestanden. Zu tun: Satz in §7 nach 6. berichtigen, Review-Haken setzen, nach dem Push `ci` und `e2e` lesen, dann Risiko-Ausgänge, Register, Lerneintrag, `git mv` und Paarungen.
