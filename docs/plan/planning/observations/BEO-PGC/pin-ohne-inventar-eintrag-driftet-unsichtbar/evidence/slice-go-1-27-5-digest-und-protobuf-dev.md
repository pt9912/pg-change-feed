**Vorgang:** slice-go-1-27-5-digest-und-protobuf-dev

**Fund:** Der Pin `protobuf-dev=31.1-r1` in der Stufe `proto` des `Dockerfile` war mit dem
Wechsel des Go-Images auf Alpine 3.25 nicht mehr beziehbar (`apk add protobuf-dev=31.1-r1`:
`unable to select packages`; `apk policy` nennt nur `31.1-r4`; gemessen im Review des Slice).
Kein Sensor meldete das vorab: Das Pin-Inventar umfasst seit
[`ADR-0146`](../../../../../adr/0146-pin-inventar-quantifizierte-regel-alle-digest-pins.md) alle
Digest-Pins, `make pin-stale-all` liest nur Referenzen mit `@sha256:`, und eine
`apk`-Paketrevision ist keine. Sie ist die dritte Form der Klasse, neben dem YAML-Matrix-Wert und
den Basis-Images der SDK-/Beispiel-Dockerfiles, und die einzige exakt gepinnte `apk`-Revision im
Baum (`git grep -E '=[0-9.]+-r[0-9]' -- Dockerfile '*/Dockerfile*' tools Makefile harness/mk`).

**Folge der Form:** Ein veralteter Digest bleibt in der Regel beziehbar; eine verschwundene
Revision bricht den Bau der Stufe `proto` auf kaltem Cache und mit ihm `make generated-sync`.
Ob eine Revision auch innerhalb eines Alpine-Zweigs verschwindet, ist nicht gemessen.
