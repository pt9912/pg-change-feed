**Vorgang:** slice-pin-digests-aktualisieren-2026-12 (Review F-1, MEDIUM; achtundzwanzigste Datei des Eintrags)

**Fund:** Die Hebung des PostgreSQL-17-Pins zog in `.github/workflows/e2e.yml` das Ermittlungsdatum am Pin nach, der Kopfkommentar derselben Datei nannte weiter „ermittelt 2026-10-03“. Das Suchmuster des Plans, `real ermittelt 2026-10-03`, trifft die Kopfzeile nicht; `make suchlauf-nachmessen` blieb grün, weil es die Zahl zum Muster misst und nicht das Muster. In der Fixrunde behoben (`81e42bbb`), das Muster ohne „real“ steht im Suchlauf des Plans.

**Form (Ausprägung):** Träger-Typ Workflow-Kommentar, Ursache ein Suchmuster mit Kontextwort vor dem gesuchten Wert. Vor dem Merge vom Reviewer gefunden; MEDIUM, daher Datei trotz Deckel. Ausgang unverändert **verkörpert**.

Quelle: `docs/reviews/review-slice-pin-digests-aktualisieren-2026-12.md` (F-1). <!-- d-check:status-provenance -->
