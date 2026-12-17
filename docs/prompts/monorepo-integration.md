# Codex-Auftrag – Zupfmanager integrieren

Arbeite im Zielrepository `bwl21/zupfnoter-ts`. Verwende als Quelle
`bwl21/zupfmanager`, Branch `feature/nuxt-ui`. Lies
[ADR 0001](../adr/0001-zupfmanager-monorepo.md) und die geltenden
Repository-Anweisungen. Prüfe beide Arbeitsstände und protokolliere die
Commit-IDs. Arbeite auf einem eigenen Integrationsbranch im Zielrepository.
Lass das Quellrepository unverändert.

**Abgrenzung** Der Speicherdienst hat einen [eigenen Auftrag](../features/speicherdienst.md).
Implementiere hier weder einen Zupfmanager-Provider noch eine API zum
Zurückschreiben von ABC-Dateien. Die Integration muss ohne diesen Dienst laufen.

## Arbeitsablauf

1. **Ausgangszustand sichern.** Ermittle die Test- und Buildbefehle aus
   Makefile, package.json und CI. Führe die Tests vor dem Import aus.
   Erzeuge mit Testdaten einen Referenzbuild mit zwei Stücken, mehreren
   Auszügen und einem Projektwert, der einen Stückwert überschreibt.
   Verwende eine temporäre Datenbank und getrennte Quell- und Ausgabeordner.
   Der Manager löscht beim Build Unterverzeichnisse des Ausgabeordners.
2. **Import isolieren.** Prüfe zuerst, ob bereits ein Import existiert.
   Übernimm die Quellen mit Historie unter `apps/zupfmanager`, etwa per
   Git-Subtree ohne Squash. Prüfe die Historie vorab auf sensible Daten
   und große Artefakte. Filtere bei Bedarf in einer separaten Importkopie
   und dokumentiere die Zuordnung zum Quellcommit. Übernimm keine lokalen
   Datenbanken, Produktivdaten oder gebauten Programme wie `zupfmanager-mac`.
   Erhalte die für Go-Embed erforderlichen Ressourcen. Trenne Import und
   funktionale Änderungen in der Commit-Historie.
3. **Workspace anbinden.** Registriere das verschachtelte Frontend im
   pnpm-Workspace. Überführe die Abhängigkeiten ins gemeinsame Lockfile.
   Nutze das Design-System und ergänze reproduzierbare Start-, Test- und
   Releasebefehle. Erhalte Go-Modul, API, Datenmodell und bisherige Aufrufe.
   Prüfe direkte Aufrufe und Reloads der lokalen Oberflächen einschließlich
   ihrer Assets. API-Fehler dürfen keinen SPA-Fallback auslösen.
4. **Vorschau anbinden.** Ergänze in der Projektstückliste die Aktionen
   „Original ansehen“ und „Projektvorschau“. Öffne ZNReview auch aus der
   Workbench mit dem aktuellen Editorinhalt. Nutze eine schreibgeschützte
   Momentaufnahme gemäß ADR. Prüfe Absender und Empfänger, behandle blockierte
   Fenster und Timeout sichtbar. Stelle sicher, dass ein fehlgeschlagener
   Aufruf kein vorheriges Stück als aktuelle Vorschau zeigt.
5. **Editor teilen.** Untersuche das ConfigEditorPanel und die vorhandenen
   Core-Helfer. Extrahiere wiederverwendbare Komponenten ohne Abhängigkeit
   von Workbench-Zustand. Integriere sie in Workbench und Projekteditor.
   Erhalte unbekannte Schlüssel und Platzhalter beim Öffnen und Speichern.
   Zeige aufgelöste Werte schreibgeschützt an. Teste die Vorrangregeln
   einschließlich verschachtelter Werte und Listen gegen den Referenzbuild.
6. **CLI ausliefern.** Baue die TS-CLI samt Workspace-Abhängigkeiten im
   Releaseprozess. Nutze die bestehende Batch-Schnittstelle in
   `apps/cli/src/index.ts` mit der optionalen JSON-Datei als drittem Argument.
   Übernimm den eingebetteten Renderer aus `internal/zupfnoter` und ersetze
   den Git-Download beim Bündeln durch die lokalen Workspace-Quellen.
   Erhalte die Formatwahl A3 (Standard), A4 und A3 + A4 für Stücke und
   ABC-Inhaltsverzeichnis. Teste
   Aufrufe mit und ohne externe Konfiguration. Ein erfolgreicher TS-Lauf ohne
   `.abc.err.log` muss gelingen. Ein Fehler beim Rendern muss weiterhin
   den Build mit einer verständlichen Diagnose abbrechen.
   Verwende dieselbe effektive Konfiguration wie die Vorschau.
   Teste einen installierten Release außerhalb des Checkouts ohne gesetztes
   `ZUPFNOTER_PATH`. Dokumentiere die benötigte Node-Version und melde eine
   fehlende Laufzeit verständlich. Bei Druckabweichungen behalte den bisherigen
   Renderer als Standard und dokumentiere die Differenzen.

## Abnahme und Abschluss

- Aus einem frischen Checkout funktionieren Go-Tests, Frontend-Build,
  betroffene Workspace-Tests und die bisherigen eigenständigen Web-Apps.
- Ein Browser-Test zeigt für dasselbe Stück den Unterschied zwischen
  Original und Projektfassung sowie eine ungespeicherte Workbench-Änderung.
  Die Prüfsummen der Originale bleiben gleich.
- Vergleiche Titel, Stücknummern, Auszüge, Seitenformate, Seitenzahlen,
  Inhaltsverzeichnis, Namen und Zuordnung der PDFs mit dem Referenzbuild.
  Prüfe sichtbare Unterschiede auch anhand gerenderter Seiten.
- Committe die Schritte getrennt. Berichte über Commit-IDs, ausgeführte
  Befehle, Ergebnisse, verbleibende Abweichungen und Rückweg. Markiere
  ungeprüfte Kriterien ausdrücklich. Veröffentliche keinen Release.
