Zustand: offen — Ausgang: **weiter offen**. Das Risiko ist real und durch
`slice-056` allein nicht reduzierbar (Required-Status-Check-Konfiguration
ist bewusst außerhalb seines Umfangs, §1). Löst sich frühestens mit einem
Folge-Slice, der eine Beobachtungs-/Alarmierungs-Maßnahme für dauerhaft
rote, nicht-blockierende Workflows liefert (z. B. ein periodischer Check
auf `N` aufeinanderfolgende rote `e2e.yml`-Läufe), oder mit einer
Nutzerentscheidung, den Workflow doch als Required-Status-Check zu
hinterlegen. Das gilt für `e2e.yml`. Für `upstream-drift` ist ein roter Lauf der
erwartete Zustand und der Server-Release der Hebe-Anlass
([`ADR-0164`](../../../../adr/0164-paket-pin-ohne-revision-und-hebe-anlass-server-release.md)
Entscheidung 2). Zähler (abgeleitet): 2× (evidence/slice-056.md,
evidence/slice-pin-digests-aktualisieren-2026-10.md).
