# Feature – Zupfmanager als Speicherdienst

**Status** Separat geplant · **Grundlage** [ADR 0001](../adr/0001-zupfmanager-monorepo.md)

Als Musiker möchte ich ein Stück aus der Projektliste in Zupfnoter bearbeiten
und am ursprünglichen Speicherort sichern. Wenn mehrere Projekte dasselbe
Original verwenden, soll die Oberfläche vor dem Speichern darauf hinweisen.
Die projektbezogenen Einstellungen bleiben beim jeweiligen Projekt.

## Eigenständiger Codex-Auftrag

Arbeite nach dem Import im Monorepo `bwl21/zupfnoter-ts` auf einem eigenen
Feature-Branch. Lies die Repository-Anweisungen und ADR 0001. Implementiere
den Speicherdienst in einem eigenen Pull-Request. Die bestehende Vorschau
und der Projektbuild müssen auch bei deaktiviertem Dienst funktionieren.

1. Untersuche `packages/storage`, den `StorageProviderAdapter`, die
   Provider-Registrierung der Workbench und die Go-API. Verwende vorhandene
   Projekt- und Stücklisten. Biete Projekte als virtuelle Ordner mit Suche
   an. Verwende IDs als Identität, damit gleiche Titel unterscheidbar bleiben.
2. Ergänze im Manager „In Zupfnoter bearbeiten“. Öffne die Workbench über
   eine Referenz auf Provider, Projekt und Stück. Lade das Original samt
   eingebetteter Stückkonfiguration. Halte die Projektfassung schreibgeschützt.
3. Ergänze einen versionierten Lese- und Schreibzugriff. Als Entwurf dienen
   `GET` und `PUT /api/v1/projects/{projectId}/songs/{songId}/abc`.
   Prüfe die Projektzuordnung und das freigegebene Quellverzeichnis auf
   dem Server. Verweigere bei fehlender Freigabe den Zugriff. Akzeptiere
   keine frei wählbaren Dateipfade. Prüfe auch Symlinks und Verzeichniswechsel.
   Beschränke lokale Zugriffe auf autorisierte Clients und prüfe die Origin.
4. Liefere beim Lesen einen starken ETag über die Originalbytes. Halte die
   Version pro geöffnetem Dokument. Fordere beim Speichern `If-Match` und
   prüfe die aktuelle Datei unmittelbar vor dem Ersetzen. Serialisiere
   konkurrierende Zugriffe auf dasselbe Original projektübergreifend.
   Bei fehlender Version antworte mit 428, bei veralteter mit 412.
   Erhalte im Konfliktfall den Entwurf und biete Vergleich oder Neuladen an.
5. Validiere den Inhalt vor dem Schreiben. Ersetze die Datei atomar über
   eine temporäre Datei im selben Verzeichnis. Aktualisiere Metadaten und
   betroffene Vorschauen. Dokumentiere und teste die Wiederherstellung,
   falls die Datei geschrieben wurde und die SQLite-Aktualisierung scheitert.
   Melde Erfolg erst nach vollständiger Synchronisierung und liefere
   den neuen ETag zurück.

Das erste Release umfasst Öffnen und Speichern vorhandener Stücke.
Anlegen, Löschen, Umbenennen und allgemeine Dateiverwaltung bleiben außerhalb
dieses Auftrags. ZNReview erhält keine Schreibrechte.

## Abnahme

Verwende ausschließlich temporäre Testverzeichnisse und eine Testdatenbank.

- Öffnen über die Projektliste und über den Provider führt zum selben
  Original. Nach dem Speichern stimmen Datei, Metadaten und erneut geladene
  Workbench überein. Projektwerte stehen weiterhin nur im Projekt.
- Zwei Projekte öffnen dieselbe Datei. Nach der ersten Änderung wird der
  zweite Speicherversuch als Konflikt erkannt. Eine zwischenzeitliche
  externe Dateiänderung löst ebenfalls einen Konflikt aus.
- Fehlende Berechtigung, fremde Projektzuordnung, Pfadausbruch, ungültiges
  ABC und Schreibfehler lassen das Original unverändert. Simuliere zusätzlich
  einen Datenbankfehler nach dem Ersetzen und prüfe den Wiederanlauf.
- Ergänze Go-API-Tests, Provider-Tests und einen Browser-Test für den gesamten
  Bearbeitungsweg. Prüfe den Betrieb ohne Provider. Dokumentiere Aktivierung,
  Zugriffsgrenzen, Konfliktbehandlung und Testergebnisse im Feature-Commit.
