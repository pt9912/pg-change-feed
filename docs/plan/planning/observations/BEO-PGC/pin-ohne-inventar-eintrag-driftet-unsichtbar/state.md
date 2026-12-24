Zustand: offen — Schwelle (3×) erreicht, Ausgang weist der Lese-Schritt der nächsten
Welle-Closure zu. Für Digest-Pins ist der Träger gebaut und der Runner-Lauf gelesen;
für die `apk`-Revision `protobuf-dev` im `Dockerfile`
(evidence/slice-go-1-27-5-digest-und-protobuf-dev.md) entscheidet
[`ADR-0164`](../../../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md):
kein Sensor, der Pin nennt die Version ohne Revision. Vorschlag für den Ausgang:
*verkörpert* in `ADR-0146` (P10) und `ADR-0164`.
Das Pin-Inventar von
[`ADR-0051`](../../../../adr/0051-cicd-pipeline-github-actions.md)
(`Accepted`) führte den PostgreSQL-17-Pin und fünf Basis-Images der
SDK-/Beispiel-Dockerfiles nicht; Sensor P10 prüft seit
[`ADR-0146`](../../../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
jede Digest-Referenz des Baums. Zähler (abgeleitet): 3× (evidence/slice-pin-digests-aktualisieren-2026-10.md,
evidence/slice-pin-digests-aktualisieren-2026-10-b.md,
evidence/slice-go-1-27-5-digest-und-protobuf-dev.md).
Träger: [`ADR-0146`](../../../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md)
(Accepted; Pin-Inventar als Regel über alle Digest-Pins, Sensor P10). Die
Hebung der gedrifteten Pins trägt
[`slice-pin-digests-aktualisieren-2026-10-b`](../../../done/slice-pin-digests-aktualisieren-2026-10-b.md),
den Sensor
[`slice-pin-stale-alle-digest-pins`](../../../done/slice-pin-stale-alle-digest-pins.md);
der Sensor ist gebaut und auf dem Runner gelesen: `upstream-drift`, Lauf
`37144584033` (`workflow_dispatch`, Stand `eb4155e5`), Schritt P10 druckt
`pin-stale-all: 15 Referenzen — 15 OK, 0 DRIFT, 0 UNBESTIMMT`. Der erste
planmäßige Nachtlauf (`schedule`) mit P10 ist nicht gelesen.
