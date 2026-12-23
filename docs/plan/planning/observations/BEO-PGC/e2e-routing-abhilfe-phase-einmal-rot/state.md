Zustand: offen — unter der Schwelle (3×), kein Ausgang zugewiesen.

Zähler (abgeleitet): **2×** (evidence/slice-sdk-sse-client-schema-table-filter-realserver.md,
evidence/slice-go-1-27-5-digest-und-protobuf-dev.md).

Prüfform: der Runner urteilt erst an der ersten Heartbeat-Zeile des neu gestarteten Prozesses
(`bf_restart_after_fault` in `tools/harness/run-integration-tests.sh`, `slice-e2e-abhilfe-erster-heartbeat`).

Ursache der beiden roten Läufe: hergeleitet, nicht gemessen — gelesen wurde `error_class` des
Vorgängerprozesses (evidence/slice-go-1-27-5-digest-und-protobuf-dev.md). Ein echter zweiter Fehler
ist nicht ausgeschlossen. Zu belegen beim nächsten Auftreten: der Runner druckt im Fehlerfall
`heartbeat_at`, `error_class`, `error_code`, den Containerzustand und das Log seit dem Neustart
(`bf_diagnose`).
