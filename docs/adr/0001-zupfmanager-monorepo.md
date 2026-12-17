# ADR 0001 – Zupfmanager in das Monorepo von Zupfnoter TS aufnehmen

**Status** Vorgeschlagen · **Datum** 17.12.2026

## Kontext

Zupfmanager verwaltet Projekte und Stücke in SQLite. Die ABC-Originale liegen
im Dateisystem. Das Go-Backend erstellt Druckdateien mit einer eingebetteten
JavaScript-CLI. Dafür braucht es Node.js. Die Vue-Oberfläche nutzt Nuxt UI.

Zupfnoter TS enthält bereits die Workbench, ZNReview, eine TypeScript-CLI
und gemeinsame Pakete. Wenn eine Projektkonfiguration in Vorschau und Druck
unterschiedlich ausgelegt wird, kann ein Anwender das Ergebnis erst nach
dem Build beurteilen. Wir wollen dieselben Regeln und Testfälle für beide Wege.

Grundlage dieser Entscheidung sind Zupfmanager `6054847` und Zupfnoter TS
`eccfce7`. Die folgenden Integrationen beschreiben das Zielbild.

## Entscheidung

Wir übernehmen Zupfmanager mit nachvollziehbarer Git-Historie nach
`apps/zupfmanager` in `zupfnoter-ts`. Das Go-Modul, SQLite und die bestehende
REST-API bleiben erhalten. Das Frontend wird Teil des pnpm-Workspace.
Workbench und ZNReview bleiben unabhängig vom Manager nutzbar und auslieferbar.

| Bereich | Verantwortung und Schnittstelle |
| --- | --- |
| Zupfmanager | Projekte, Stückzuordnung, Quelldateien, Projektwerte und Druckaufträge |
| Zupfnoter Core | ABC-Auswertung und gemeinsame Konfigurationslogik |
| Konfigurationseditor | Wiederverwendbare Vue-Komponenten aus der Workbench, mit getrennten Kontexten für Stück und Projekt |
| ZNReview | Schreibgeschützte Vorschau eines Originals oder der für den Build aufgelösten Projektfassung |
| CLI | Versionierter Renderer aus dem Workspace, automatisch mit Zupfmanager ausgeliefert |
| Speicherdienst | Eigenes Feature für dauerhaften Zugriff auf Originale über einen Storage-Provider |

### Übergabe an ZNReview

Manager und Workbench übergeben eine Momentaufnahme. So kann die Workbench
auch ungespeicherte Änderungen anzeigen. Die lokale Distribution liefert die
Oberflächen unter derselben Origin aus. Ein möglicher Transport ist ein
Handshake per `postMessage` mit Prüfung von Origin, Fenster und Anfragenkennung.
ABC-Inhalt und lokale Pfade gehören weder in URLs noch in Browserprotokolle.
Die Vorschau benötigt keinen Schreibzugriff und keinen eingerichteten Provider.

### Konfiguration und Druck

Der Projekteditor speichert nur explizite Projektwerte. Platzhalter wie
`#{PREFIX}`, `#{the_index}` und `#{sampleId}` bleiben bis zur Auswertung erhalten.
Der Manager verwaltet weiterhin eigene Felder wie `folderPatterns`.
Die effektive Konfiguration wird für denselben Stückindex und dieselben
Build-Parameter einmal nach den bestehenden Vorrangregeln ermittelt und für
Vorschau und Druck verwendet. Sie darf nie in das Original zurückfließen.

Die ursprüngliche CLI `1.15-1-g79f36737` wurde im Feature-Branch durch
das eingebettete Bundle von Zupfnoter TS 0.18.3 ersetzt.
Zupfnoter TS enthält bereits `@zupfnoter/cli` in `apps/cli`. Deren
Batch-Aufruf `zupfnoter <sourcepattern> <targetfolder> [config.json]`
unterstützt die separate Projektkonfiguration als drittes Argument.
Wir nutzen diese Schnittstelle und prüfen den Vorrang gegenüber eingebetteten
Werten. Der TS-Renderer schreibt SVG und PDF. Der Manager muss auch ohne
die bisher erwartete Datei `<datei>.abc.err.log` einen erfolgreichen Lauf
erkennen und Fehler über Exitcode und Standardfehlerausgabe melden.

Für Stücke und ABC-Inhaltsverzeichnis gilt das beim Build gewählte Format.
A3 ist voreingestellt. A4 und A3 + A4 können explizit gewählt werden. Der
CLI-Pfad entfällt für Anwender. Die Node-Laufzeit bleibt zunächst Voraussetzung.

## Alternativen und Folgen

Getrennte Repositories mit versionierten npm-Paketen erlauben unabhängige
Releasezyklen, erfordern aber abgestimmte Veröffentlichungen für Änderungen
an Renderer, Editor und Datenformat. Im Monorepo kann ein Commit alle
betroffenen Anwendungen samt gemeinsamen Tests aktualisieren. Dafür muss
die CI Go und pnpm unterstützen und Änderungen an gemeinsamen Paketen erkennen.

Eine Neuentwicklung des Backends in TypeScript würde eine Laufzeit einsparen,
aber Datenzugriff, Migrationen und Druckabläufe erneut zur Prüfung stellen.
Wir behalten deshalb das Go-Backend bei.

## Einführung und Rückweg

Der [Integrationsauftrag](../prompts/monorepo-integration.md) trennt Import,
Vorschau, Editor und CLI in prüfbare Schritte. Bis zur Abnahme bleibt der
bisherige Release nutzbar. Der Import erfordert keine Datenbankmigration.
Für Vergleiche mit der alten CLI kann der Stand vor der Umstellung in
einem separaten Checkout gebaut werden.

Der [Speicherdienst](../features/speicherdienst.md) erhält einen eigenen
Auftrag und eine eigene Freigabe. Erst dieses Feature ermöglicht das
Zurückschreiben aus der Workbench in die ursprüngliche ABC-Datei.
