# BEO-PGC/e2e-fehlerklasse-des-vorgaengers-als-beleg

**Sub-Area:** `*`/`PGC` (Repo-weite Default-Sub-Area — betrifft die E2E-Tests in
`test/integration/integration_test.go` und ihren Runner
`tools/harness/run-integration-tests.sh`).

Die Beobachtung: `awaitHeartbeatErrorClass` wartet, bis `error_class` in `cdc.heartbeat` den
erwarteten Wert trägt, und prüft nicht, welcher Prozess ihn schrieb. Nach einem Neustart steht dort
bis zum ersten Heartbeat des neuen Prozesses der Wert des Vorgängers. Endete der Vorgänger mit
derselben Klasse, kann der Test diesen Wert als Beleg nehmen und **zu früh grün** werden, ohne dass
der neue Prozess einen Fehler meldete.

**Hergeleitet, nicht gemessen:** gelesen am Code (Stand `8f5b2d22`), kein Fall bekannt, keine
Mutation gefahren.

**Betroffene Stellen:** `TestE2ESchemaChangeIncompatibleTypeChange` und
`TestE2ETransformationRuleNotApplicableEndsCaptureWithSchemaClass`. Beiden geht im Runner ein
Neustart nach einem Ende mit der Klasse `schema` voraus, der nur auf `healthy` wartet, nicht auf
einen neuen Heartbeat. Beim zweiten Test prüft der Runner danach zusätzlich den beendeten Container
und das Log.

**Abgrenzung:** `BEO-PGC/e2e-routing-abhilfe-phase-einmal-rot` hat denselben Mechanismus als
hergeleitete Ursache, aber den umgekehrten Ausgang: dort wird eine Runner-Phase falsch rot, hier ein
Go-Test falsch grün. Ein rotes Auftreten dort ist kein Auftreten hier.

**Warum das zählt:** Ein falsches Grün meldet niemand; der Beleg für den sichtbaren
`schema`-Fehler wäre leer.
