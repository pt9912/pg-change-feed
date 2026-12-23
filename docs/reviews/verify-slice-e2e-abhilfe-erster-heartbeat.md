# Verifikation slice-e2e-abhilfe-erster-heartbeat

**Rolle:** Verifier (Modul 11) · **Datum:** 2026-12-23 · **Stand:** `f16147b8`, Diff `0803f6a3..f16147b8`, nicht gepusht.
**Gegenstand:** Slice-Plan `slice-e2e-abhilfe-erster-heartbeat` gegen seine DoD, seine ADR-Bezüge und den Code.
**Eingang:** DoD-Bestätigung und Belege des Implementers (Plan §7); Review [`review-slice-e2e-abhilfe-erster-heartbeat.md`](review-slice-e2e-abhilfe-erster-heartbeat.md) (F-1 LOW, F-2 und F-3 INFO; nicht merge-blockierend).
**Bezug:** [`LH-QA-POR-003`](../../spec/lastenheft.md), [`LH-FA-ADM-003`](../../spec/lastenheft.md), [`ADR-0112`](../plan/adr/0112-transformationsform-deklarative-regeln-vor-persistenz.md) Folgepflicht 5, [`ADR-0140`](../plan/adr/0140-routing-nichtanwendbarkeit-erreichbarkeit-und-abhilfe-grenze.md).

## Verdikt: BESTANDEN

Die drei Liefer-Punkte sind erfüllt, keine DoD-Verletzung. Offen sind der Lauf `e2e` nach dem Push auf PostgreSQL 17 und 18 (Closure-Trigger, Plan §5) und die Closure-Pflichten des Planners. Ein INFO zum Plan-Text (4.).

## 1. DoD einzeln

| DoD-Punkt | Befund | Beleg (selbst gefahren, soweit nicht anders genannt) |
|---|---|---|
| Liefer-Punkt 1: Prüfform | erfüllt | Drei Aufrufe der Startfunktion: einer in der Transformationsphase, zwei über `rn_abhilfe` für Routing (b) und (c). Frist 30 s und Rot bei jeder gesetzten Klasse am Code gelesen; die Prüfung nach `applied` steht unverändert dahinter. Alte Form rot, neue Form grün am selben Eingriff (2.) |
| Liefer-Punkt 2: Diagnose | erfüllt | In beiden Phasen je einmal gedruckt, mit Heartbeat-Zeile, Klasse, Code, Containerzustand, Ausgang und Log (2.). Außerhalb des Fensters druckt der rote Lauf der Routing-Phase nur die Meldung: übernommen (Plan §7, abgelehnte zweite Regel; Review, gelöschte Marke). Suche nach DSN, Passwort und den drei Token-Werten in beiden Diagnosen: 0 Treffer |
| Liefer-Punkt 3: Bewusstes Brechen | erfüllt | (a) und (b) wiederholt, gleiche Ausgänge und gleiche tragende Zeilen wie in Plan §7. (c) und (d) sind Zusatz des Implementers und nicht wiederholt |
| `make test-integration` vollständig | erfüllt, Lauf übernommen | Nicht wiederholt; die Zuordnung des Protokolls zum committeten Runner ist geprüft (3.) |
| `make gates` grün | erfüllt | Protokoll des Implementers gelesen; der eigene Lauf am committeten Endstand steht in der Rückmeldung an den Planner, weil er nach diesem Commit läuft |
| Review durchgeführt | erfüllt | Report in `329532c2`; die drei Befunde sind in `f16147b8` nachgezogen |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | noch offen | Planner-Arbeit |

## 2. Eigene Läufe

Klon am Stand `f16147b8` außerhalb des Arbeitsbaums, Image `:dev` aus dem Bau des Implementers (`2010ce02…`; zwischen `0803f6a3` und `f16147b8` ändert sich keine Datei unter `internal/`, `cmd/`, `test/` oder am `Dockerfile`), PostgreSQL 18, nacheinander. Exit-Code je Lauf direkt gelesen. Die Kurzläufe sind neu aus den committeten Runnern erzeugt; die Skripte des Implementers sind damit gleich, bis auf den Kommentar, den Plan §7 nennt.

| Lauf | Exit | Dauer | Tragende Zeile |
|---|---|---|---|
| (a) alte Form, Sperre 12 s auf der Heartbeat-Zeile | 1 | 42 s | `ein zweiter schema-Fehler nach der Abhilfe (error_class=schema)`; die Zeile stand nach `applied` noch auf dem Zeitstempel des alten Prozesses |
| (a) neue Form, derselbe Eingriff | 0 | 47 s | Heartbeat-Zeile nach `applied` neu und ohne Klasse; Fall (b) der Routing-Phase abgeschlossen |
| (b) neue Form, zweite Routing-Regel | 1 | 33 s | `die erste Heartbeat-Zeile des neu gestarteten Prozesses trägt einen Fehlerzustand (error_class=schema)`; Diagnose mit `PCF-E4005`, `Zustand=exited Ausgang=1` |
| Transformationsphase, echter zweiter Fehler | 1 | 56 s | dieselbe Meldung mit dem Namen der Transformationsphase; Diagnose mit `PCF-E4003`, `Zustand=exited Ausgang=1` |
| Transformationsphase, untauglicher Eingriff (zwei Läufe) | 0, 0 | 55 s, 63 s | Phase „belegt“; der Server lehnte die zusätzliche Regel ab (`PCF-E8022`), ein zweiter Fehler entstand nicht |
| `make suchlauf-nachmessen PLAN=<Plan>` (vor diesem Report) | 0 | — | alle Zeilen stimmen |
| `make doc-immutable RANGE=0803f6a3..f16147b8` | 0 | — | `0 Befund(e)`; kein Form- und kein Umzugs-Commit in der Range |

**Fehlerfall der Transformationsphase** (bis hierher ungeprüft): bei beendetem Prozess wurde die Spalte `other` entfernt und eine Zeile eingefügt. Der neue Prozess endete daran vor seinem ersten Heartbeat, und die Phase wurde in Schritt 2 rot. Am Code entspricht sie der Routing-Phase: Start über dieselbe Funktion direkt nach der Prüfung auf `pending`, dann `healthy`, `applied`, die bestehende Prüfung, die wiedererschienene Zeile und unmittelbar danach das Löschen der Marke.

Ein erster Anlauf dieser Läufe endete viermal mit Exit 1 vor dem Aufbau, weil er nicht aus dem Klon heraus gestartet war; er sagt nichts über den Gegenstand.

## 3. Voller Lauf: gehört das Protokoll zum committeten Runner?

Ja.

- SHA-256 des Runners im Protokollvermerk vor dem Lauf, an `4a8974d3` und an `f16147b8`: dreimal `0469e6d5…`. Letzte Änderung der Datei 19:23:06, das Protokoll endet 19:49:02; dazwischen blieb der Runner unverändert.
- Das Protokoll sagt, dass der Lauf `docs/user/e2e-abdeckung.md` geschrieben hat; die Datei trägt denselben Zeitpunkt 19:49:02. Ihre 59 Runner-Zeilen sind aus dem committeten Runner nachgerechnet und stimmen alle. Ohne die Zeilennummern ist sie an beiden Ständen gleich (SHA-256 `35a9c69c…`).
- Exit 0; beide Abhilfe-Phasen „belegt“; Zeilen der Diagnose: 0; Schlusszeile mit 21 Go-Zeilen und 59 Bash-Zeilen. Die Messzeilen nennen PostgreSQL 18.6.

## 4. Plan gegen Code

| Plan §3 | Code |
|---|---|
| Startfunktion, Diagnose, Aufruf in beiden Phasen | wie geplant |
| Aufruf der Diagnose im `cleanup`-Trap | Nachzug des Implementers, im Plan benannt und begründet |
| Target-Vertrag, zwei Absätze | wie geplant; sie beschreiben das gemessene Verhalten |
| Abdeckungstabelle | nur Zeilennummern bewegt |
| Abgrenzung §1 (Server-Code, Takt, Workflows, `awaitHeartbeatErrorClass`) | eingehalten: keine dieser Dateien im Diff |

**ADR-Konformität:** Die Abhilfe-Zusagen aus [`ADR-0112`](../plan/adr/0112-transformationsform-deklarative-regeln-vor-persistenz.md) Folgepflicht 5 und [`ADR-0140`](../plan/adr/0140-routing-nichtanwendbarkeit-erreichbarkeit-und-abhilfe-grenze.md) (Antrag bei stehendem Prozess, `applied` nach Neustart, Transaktion erscheint, kein zweiter `schema`-Fehler) werden unverändert geprüft. Die Begründung der Prüfform trägt am Server-Code: Heartbeat und Fehlermeldung setzen beide den Zeitstempel, und der Heartbeat-Zug ist beendet, bevor der Fehlerzustand geschrieben wird.

**V-1 (INFO).** Plan §3, zweite Zeile der Tabelle „Warum sie nicht schwächer ist“: auch nach dem Nachzug zu F-3 steht dort, die Prüfung nach `applied` lese einen Fehler nach dem ersten Heartbeat. Sie wird nur bei der Klasse `schema` rot. Endet der Prozess mit einer anderen Klasse, nachdem `healthy`, `applied` und die Zeile vorliegen, bleibt die Phase an dieser Stelle grün (gelesen, nicht gefahren). Das war vor dem Slice ebenso; die DoD verlangt nur, dass diese Prüfung stehen bleibt. Kein Hindernis für die Closure.

## 5. Offen

- `e2e` nach dem Push, PostgreSQL 17 und 18, im ersten Versuch grün (Plan §5, §6 Risiko 1). PostgreSQL 17 ist lokal nicht gelaufen.
- §6 Risiko 2 (Ursache hergeleitet) bleibt richtig beschrieben: (a) zeigt den Mechanismus, nicht die Ursache der beiden roten CI-Läufe.
- §6 Risiko 3 (`awaitHeartbeatErrorClass`) braucht bei der Closure einen Ausgang.
