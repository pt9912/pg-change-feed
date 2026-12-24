# BEO-PGC/paketquelle-429-faerbt-ci-lauf-rot

**Sub-Area:** `*`/`PGC` (Repo-weite Default-Sub-Area — betrifft die Workflows und
Dockerfiles, die Pakete aus dem Netz laden, keine eigene Sub-Area im Sinn der
Modus-Deklaration).

Die Beobachtung: Ein Workflow-Lauf nach dem Push endet rot, weil eine öffentliche
Paketquelle den Abruf mit HTTP 429 ablehnt. Konkret bricht der Kotlin-Job von
`examples` beim Image-Bau in `./gradlew --no-daemon help` ab, weil
`repo.maven.apache.org` drosselt. Kein Test läuft, und der zweite Versuch am selben
Stand ist grün.

**Warum das zählt:** Das Rot sagt nichts über den Stand. Jedes Auftreten kostet
einen Neustart samt Freigabe und das Lesen des Logs, und es hält eine Closure auf,
deren Trigger ein grüner Lauf ist.

**Abgrenzung.** `BEO-PGC/nicht-reproduzierbarer-test-ausfall` zählt rote Tests ohne
bekannte Ursache; hier läuft kein Test, und die Ursache steht im Log.
`BEO-PGC/nicht-blockierender-workflow-alarmmuedigkeit` betrifft rote Läufe, die
niemand liest.

## Benannt, nicht gezählt

HTTP 429 von Docker Hub bei Registry-Abfragen am Messhost
(`slice-pin-stale-alle-digest-pins`, `slice-pin-digests-aktualisieren-2026-12`):
eine andere Quelle, lokal und ohne roten Workflow-Lauf.
