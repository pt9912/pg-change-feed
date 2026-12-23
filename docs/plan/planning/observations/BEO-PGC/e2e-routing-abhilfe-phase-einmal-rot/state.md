Zustand: offen — unter der Schwelle (3×), kein Ausgang zugewiesen.

Zähler (abgeleitet): **2×** (evidence/slice-sdk-sse-client-schema-table-filter-realserver.md,
evidence/slice-go-1-27-5-digest-und-protobuf-dev.md).

Ursache: hergeleitet, nicht gemessen — die Prüfung kann `error_class` des Vorgängerprozesses lesen,
bevor der erste Heartbeat des neuen Prozesses das Feld löscht
(evidence/slice-go-1-27-5-digest-und-protobuf-dev.md). Zu belegen durch das Log des
Feed-Containers und `heartbeat_at` im Fehlerfall.
