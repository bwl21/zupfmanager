# Changelog

## [Unreleased] - seit v-0.2.0

**15 Commits** mit Fokus auf Frontend-UI und Feature-Verbesserungen.

### Features

- **Genre-Verwaltung**: Dropdown mit Vorsets (altchr, neuchr, saek, klass) + Freitext
- **Song-Editor**: Z-Felder (Genre, Copyright, TocInfo) editierbar
- **Sortierung**: Klickbare Spaltenköpfe in Song-Tabelle
- **Filter**: Import-Ergebnisse nach Status filterbar
- **Toast/Confirm-System**: Benutzer-Feedback & Bestätigungen
- **Breadcrumbs**: Navigation verbessert

### Improvements

- UI: Full-width Layout, Pagination entfernt
- Sticky Header
- ProjectSongManager mit Filteranzahl
- Nur optionale Song-Felder updaten wenn vorhanden
- ESLint-Fehler behoben

### Fixes

- Frontend Serving & API Routes
- Debug Logging

### Commit History

| Commit | Message |
|--------|---------|
| 36a8a5b | fix: frontend serving, API routes, and debug logging |
| ace71c7 | feat: Fix ESLint error in EditProjectSongModal |
| 85176dc | Support editing Z: fields (genre, copyright, tocinfo) for songs |
| 6cf4364 | Only update optional song fields if they exist in ABC file |
| a0805c5 | Add filterable import results by action status |
| c4d2ff1 | UI improvements: full-width layout, remove pagination, remove project search |
| d2eb921 | feat: #11 fehlende Songs beim Import markieren, #12 Paginierung für Song-Liste |
| 2c33362 | feat: Genre-Auswahl mit vordefinierten Optionen (altchr, neuchr, saek, klass) + Freitext |
| 83814c0 | fix: ProjectSongManager - klickbare Spaltenköpfe zum Sortieren + Anzahl gefilterter Songs |
| bab6e82 | feat: Breadcrumbs, Song-Tabelle, Genre-Edit, ProjectSong sortierbar |
| 6e84839 | feat: Sticky Header, Toast/Confirm-System, Delete-Implementierung |
| 2009cbc | docs: Zusammenfassung nach Prioritäten-Update aktualisiert (13 Hoch, 15 Mittel) |
| e69c495 | docs: TanStack Table Empfehlung durch plain Vue 3 Ansatz ersetzt |
| 025dca5 | docs: Benutzerwunsch Sticky Header ergänzt (4.7) |
| a7a48b7 | docs: UI-Analyse und Verbesserungsvorschläge für Zupfmanager |
