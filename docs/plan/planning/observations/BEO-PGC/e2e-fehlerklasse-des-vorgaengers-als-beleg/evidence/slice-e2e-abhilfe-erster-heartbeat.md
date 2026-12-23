**Vorgang:** slice-e2e-abhilfe-erster-heartbeat

**Fund:** Beim Suchlauf nach der Prüfform der Abhilfe-Phasen fiel `awaitHeartbeatErrorClass` in
`test/integration/integration_test.go` auf: die Funktion kehrt beim ersten Lesen von `schema` zurück
und liest `heartbeat_at` nicht. Der Slice schloss sie aus seinem Umfang aus (Plan §1) und führte sie
als Risiko (Plan §6). Ursprung: am Code gelesen; dass ein Test dadurch falsch grün wird, ist
hergeleitet, ein Fall ist nicht bekannt.
