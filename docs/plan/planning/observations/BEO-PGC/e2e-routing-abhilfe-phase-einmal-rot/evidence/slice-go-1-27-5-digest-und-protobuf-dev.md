**Vorgang:** slice-go-1-27-5-digest-und-protobuf-dev

**Fund:** Der `e2e`-Lauf 51342273313 am Commit `66993a09` (2026-12-23) endete im Job
158616316010 (`image + test-integration (PostgreSQL 17)`) mit `failure`; die letzte
Runner-Zeile ist „Routing-Nichtanwendbarkeit und Abhilfe (b) — ein zweiter schema-Fehler nach
der Abhilfe (error_class=schema)“ um 13:47:03 UTC, 6 s nach dem Beginn der Phase. PostgreSQL 18
war im selben Lauf grün, einen Rerun gab es nicht. `da9ff214..66993a09` ändert nur zwei Dateien
unter `docs/`; der Slice ist der Vorgang des Commits, nicht die Ursache. Am Stand `1c6d85ec`
sind beide Legs grün (Lauf 51346295146). Ursprung: gemessen mit `gh run view`, dem Job-Log und
`git diff --stat`.

**Gelesen am Code (Stand `8961015b`):**

- `rn_abhilfe` in `tools/harness/run-integration-tests.sh` liest `error_class` aus
  `cdc.heartbeat` einmal, unmittelbar nach `bf_await_applied`, ohne Wartegrenze.
- Der Neustart setzt `error_class` nicht zurück; das tut erst `UpsertHeartbeat`
  (`internal/adapters/driven/postgresstorage/queries/queries.go`). `runHeartbeat`
  (`internal/bootstrap/wiring.go`) schreibt zum ersten Mal nach einem vollen Takt von 5 s.
- `runAdministration` verarbeitet offene Anträge sofort beim Start, ohne auf einen Takt zu
  warten.
- `--healthcheck` prüft nur das Alter der Zeile (Schwelle 15 s), nicht `error_class`; der
  Fehler-Upsert des Vorgängerprozesses setzt den Zeitstempel ebenfalls. `compose.yaml` prüft im
  Takt von 5 s, gleich dem Heartbeat-Takt.

**Ursache, hergeleitet und nicht gemessen:** `healthy` und `applied` können vor dem ersten
Heartbeat des neuen Prozesses vorliegen; die Prüfung liest dann den Wert des Vorgängerprozesses
und meldet einen zweiten Fehler, den es nicht gab. Das Job-Log trägt das Log des Feed-Containers
nicht; ein echter zweiter Fehler ist damit nicht ausgeschlossen.

**Benannt, nicht gezählt:** Dieselbe Prüfform steht in der Phase
„Transformationen-Nichtanwendbarkeit und Abhilfe“ (`ta_second_fault`). Dort war der erste Versuch
des `e2e`-Laufs 49038155546 von PR #16 rot (Job 150837849118, PostgreSQL 17, dieselbe Meldung),
der zweite grün.
