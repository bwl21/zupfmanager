# Zupfmanager UI-Analyse und Verbesserungsvorschläge

**Stand:** 2026-02-17  
**Tech-Stack:** Vue 3, TypeScript, Tailwind CSS, TanStack Query, Pinia, Vue Router

---

## 1. Architektur-Überblick

```
App.vue
├── AppHeader.vue (Navigation, Working Directory, VersionInfo)
├── DashboardView.vue (Startseite mit Statistiken & Quick Actions)
├── ProjectsView.vue (Projektliste + Create/Edit Modal)
│   └── ProjectDetailView.vue
│       ├── ProjectSongManager.vue (Songs verwalten, Difficulty, Priority)
│       │   ├── AddSongModal.vue
│       │   ├── EditProjectSongModal.vue
│       │   └── PreviewModal.vue
│       ├── ProjectBuildManager.vue (Build starten, History)
│       │   ├── BuildConfigModal.vue
│       │   └── BuildStatusModal.vue
│       └── ProjectConfigModal.vue
├── SongsView.vue (Song-Liste mit Suche & Filter)
│   └── SongDetailView.vue
│       └── AddToProjectModal.vue
└── ImportView.vue (Import von Einzeldatei oder Verzeichnis)
```

---

## 2. Identifizierte Probleme & Verbesserungsvorschläge

### 2.1 Navigation & Orientierung

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Kein Breadcrumb:** Auf Detail-Seiten fehlt eine klare Positionsanzeige. Der „Back"-Button nutzt `$router.back()`, was bei direkten Links ins Leere laufen kann. | **Breadcrumb-Navigation** einführen (z.B. `Dashboard > Projects > Projektname`). `$router.back()` durch explizite `RouterLink`s ersetzen. | Hoch |
| **Active-Link-Erkennung:** `active-class` auf `RouterLink` funktioniert nur bei exakter Übereinstimmung. `/projects/5` markiert „Projects" nicht. | `exact-active-class` für `/` verwenden; für `/projects` und `/songs` ein `isActive`-Computed nutzen, das auch Subrouten abdeckt. | Mittel |
| **Kein Feedback bei Seitenwechsel:** Bei langsamen API-Antworten gibt es keinen visuellen Hinweis, dass eine Seite lädt. | Globalen Loading-Indicator in `AppHeader` oder als Top-Bar-Progress einführen (z.B. NProgress oder eigene Tailwind-Lösung). | Mittel |

### 2.2 Fehlermeldungen & Bestätigungen

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **`alert()` und `confirm()` für Benutzerinteraktion:** Wird in `SongsView.vue`, `ProjectsView.vue`, `ProjectSongManager.vue`, `AddSongModal.vue` u.a. verwendet. Wirkt veraltet, blockiert den Thread und ist nicht stylebar. | **Eigene Bestätigungs- und Toast-Komponenten** erstellen. Ein `ConfirmDialog.vue` (modal) und ein `ToastNotification.vue` (nicht-blockierend). | Hoch |
| **Fehlermeldungen sind rein technisch:** z.B. `error.message` wird direkt angezeigt. Nutzer sehen ggf. Axios-Fehlermeldungen. | Fehler in benutzerfreundliche Texte übersetzen. Eine zentrale `formatError()`-Funktion, die HTTP-Statuscodes und bekannte Fehlerfälle mapped. | Mittel |
| **Erfolgsrückmeldungen fehlen:** Nach dem Erstellen, Bearbeiten oder Löschen von Elementen gibt es kein positives Feedback (außer `console.log`). | Toast-Benachrichtigungen für Erfolgsaktionen: „Projekt erfolgreich erstellt", „Song zum Projekt hinzugefügt", etc. | Hoch |

### 2.3 Song-Verwaltung (SongsView)

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Keine Paginierung:** Alle Songs werden gleichzeitig geladen und angezeigt. Bei hunderten Songs wird die Seite langsam. | **Paginierung oder Infinite Scroll** einführen. Parameter `page` und `limit` an die API übergeben. | Hoch |
| **Such-Filter standardmäßig nur „Title":** `filename` und `genre` sind standardmäßig deaktiviert. Nutzer müssen diese erst aktivieren, was nicht offensichtlich ist. | Filter-Buttons klarer als Toggle beschriften (z.B. mit Checkbox-Icons). Alternativ: Standardmäßig alle Felder durchsuchen und Filter nur zum Einschränken anbieten. | Mittel |
| **Delete-Button direkt in der Karte sichtbar:** Der Lösch-Button ist auf jeder Song-Karte direkt sichtbar, was versehentliches Löschen begünstigt. | Delete in ein Dropdown-Menü (drei Punkte „⋯") verschieben. Oder: Nur bei Hover anzeigen. | Niedrig |
| **Keine Sortierung:** Songs können nicht nach Titel, Genre, oder Datum sortiert werden. | Sortier-Dropdown mit Optionen: Titel (A-Z/Z-A), Genre, zuletzt geändert. | Mittel |

### 2.4 Projekt-Verwaltung (ProjectsView / ProjectDetailView)

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Projekt-Karten zeigen wenig Informationen:** Nur Titel, Short Name und ID. Es fehlt z.B. die Anzahl der Songs oder der Build-Status. | **Song-Anzahl** und **letzten Build-Status** auf der Projektkarte anzeigen. | Mittel |
| **Delete-Funktionalität im ProjectDetailView ist ein TODO:** `confirmDelete` loggt nur nach console. | Die tatsächliche Lösch-Mutation implementieren (analog zu ProjectsView). | Hoch |
| **Redundante Edit-Möglichkeiten:** Edit-Icon auf Projektkarte in der Liste UND „Edit Project"-Button im Detail. Das Modal-Formular in ProjectsView und EditProjectModal sind getrennte Implementierungen. | Ein einzelnes `EditProjectModal` für beide Kontexte nutzen, um Codeduplizierung zu vermeiden. | Niedrig |
| **Checkbox-Label „Use default configuration":** Unklar, was „default configuration" bedeutet. | Tooltip oder Hilfetext hinzufügen, der erklärt, was die Default-Konfiguration enthält. | Niedrig |

### 2.5 ProjectSongManager (Song-Liste im Projekt)

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Unübersichtliches Layout:** Song-Name, Difficulty-Dropdown, Priority-Dropdown und 3 Aktions-Buttons (Preview, Edit, Remove) stehen nebeneinander in einer Zeile. Auf kleinen Bildschirmen wird es eng. | Layout in **zwei Zeilen** aufteilen: Zeile 1: Song-Info + Badges; Zeile 2: Aktionen. Oder: Aktions-Buttons in ein „⋯"-Dropdown. | Hoch |
| **Keine Drag-and-Drop-Sortierung:** Songs können nicht per Drag-and-Drop umsortiert werden, obwohl Priority existiert. | Entweder Drag-and-Drop mit einer Bibliothek wie `vuedraggable` einbauen, oder die Sortierung nach Priority automatisch beibehalten. | Niedrig |
| **Difficulty und Priority als native `<select>`:** Visuell inkonsistent mit dem restlichen Design. | Durch custom Tailwind-Dropdowns ersetzen oder zumindest ein konsistentes Styling sicherstellen. | Niedrig |

### 2.6 Import-Funktionalität (ImportView)

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Kein Datei-Upload:** Dateien können nur über Server-Pfade importiert werden. In einer Web-Anwendung erwartet man File-Upload via Browser. | **Drag-and-Drop File Upload** implementieren (`<input type="file">`). Als ergänzende Option neben dem Pfad-Import. | Hoch |
| **Doppelter `onMounted`-Hook:** `ImportView.vue` hat zwei separate `onMounted`-Aufrufe (Zeile 268 und 271), die beide `loadLastImportPath` aufrufen. | Zu einem einzigen `onMounted` zusammenführen. | Mittel |
| **Kein Fortschrittsbalken bei Verzeichnis-Import:** Bei vielen Dateien gibt es nur den `Importing...`-Text. | Progress-Feedback via WebSocket oder Polling einbauen (der `websocket.ts`-Service existiert bereits). | Mittel |

### 2.7 Preview-Funktionalität (PreviewModal / ProjectPreviewModal)

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **ABC-Verzeichnis muss manuell eingegeben werden:** Nutzer müssen den Pfad zum ABC-Verzeichnis kennen und tippen. | Das `abc_file_dir_preference` des Projekts automatisch als Default setzen (wird teilweise schon gemacht, aber im PreviewModal innerhalb des ProjectSongManagers muss der Nutzer trotzdem oft manuell eingreifen). | Mittel |
| **PDF wird nur als Dateiname angezeigt, ohne Inline-Vorschau:** Der „Open"-Button öffnet ein neues Tab. | **Inline PDF-Viewer** (z.B. `<iframe>` oder PDF.js) direkt im Modal. | Niedrig |
| **Zwei redundante Preview-Modals:** `PreviewModal.vue` und `ProjectPreviewModal.vue` mit nahezu identischem Code. | Zu einer einzigen Komponente konsolidieren, die kontextabhängig (Einzel-Song vs. Projekt) arbeitet. | Mittel |

### 2.8 Responsivität & Mobile

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Mobile Menü schließt nicht automatisch bei Navigation:** Der Nutzer muss manuell das Menü schließen (teilweise gelöst mit `@click="mobileMenuOpen = false"`). | Einen Router-Guard oder `watch(route, ...)` hinzufügen, der das Menü bei Routenwechsel schließt. | Niedrig |
| **Working-Directory im Header nur auf Desktop sichtbar (`hidden md:flex`):** Mobile Nutzer sehen es nicht. | In das Mobile-Menü integrieren. | Niedrig |
| **Modals sind nicht keyboard-accessible:** Kein Focus-Trapping, kein Escape-to-Close, keine ARIA-Attribute. | `@keydown.escape` und Focus-Trapping für alle Modals implementieren. ARIA-Rollen (`dialog`, `aria-modal`) hinzufügen. | Mittel |

### 2.9 Allgemeine UX-Verbesserungen

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Loading-Indicator wird NACH dem Content angezeigt:** In `DashboardView` steht der Loading-Spinner unter den Statistik-Karten, die bereits (mit Nullwerten) gerendert sind. | Loading-State VOR dem Content anzeigen oder die Karten mit Skeleton-Loadern versehen. | Mittel |
| **Keine Empty-State-Illustration für Dashboard:** Wenn keine Projekte/Songs existieren, zeigt das Dashboard „0" an, aber keine Anleitung für den Einstieg. | Bei 0 Projekten und 0 Songs einen Onboarding-Wizard oder zumindest prominente Hinweise anzeigen. | Niedrig |
| **Keine Keyboard-Shortcuts:** Häufige Aktionen (Neues Projekt, Import, Suche) haben keine Tastaturkürzel. | `Ctrl+K` für globale Suche, `Ctrl+N` für neues Projekt. `useMagicKeys` aus VueUse nutzen. | Niedrig |
| **Keine Undo-Möglichkeit bei Löschaktionen:** Songs und Projekte werden sofort gelöscht. | Soft-Delete mit Undo-Toast implementieren (z.B. „Song gelöscht. [Rückgängig]" für 5 Sekunden). | Niedrig |

---

## 3. Code-Qualität & Wartbarkeit

| Problem | Vorschlag | Priorität |
|---------|-----------|-----------|
| **Inkonsistenter State-Management-Ansatz:** `ProjectSongManager` nutzt manuelle `ref`-basierte Datenverwaltung, während andere Views `useQuery` aus TanStack verwenden. | Alle Datenabfragen auf TanStack Query vereinheitlichen, um konsistentes Caching, Refetching und Error-Handling zu gewährleisten. | Mittel |
| **Duplizierter Modal-Code:** `AddSongModal` und `AddToProjectModal` haben fast identischen Code für Song-Konfiguration (Difficulty, Priority, Comment). | Gemeinsame `SongConfigForm.vue`-Komponente extrahieren. | Niedrig |
| **Kein zentrales Fehler-Handling:** Jede Komponente behandelt Fehler individuell mit unterschiedlichen Mustern. | Einen globalen Error-Handler via TanStack Query `onError`-Callback oder ein Axios-Interceptor konfigurieren. | Mittel |
| **`console.log` in Produktion:** Diverse Debug-Logs in `ProjectSongManager`, `ImportView`, `ProjectDetailView`. | In Produktion entfernen oder durch conditional logging ersetzen. | Niedrig |

---

## 4. Benutzerwünsche (Feature-Requests)

### 4.1 Genre bearbeitbar machen (Song & Projekt-Song)

**Ist-Zustand:** Genre wird in `SongsView` und `SongDetailView` nur als Anzeige-Badge dargestellt. Es gibt kein Eingabefeld zum Bearbeiten, weder auf Song-Ebene noch im Projekt-Kontext.

**Soll-Zustand:**
- **SongDetailView:** Inline-Edit für Genre hinzufügen (z.B. Klick auf den Badge öffnet ein Eingabefeld oder Dropdown mit bestehenden Genres als Vorschläge).
- **ProjectSongManager:** Genre-Spalte in der Song-Liste, ebenfalls inline editierbar (analog zu Difficulty/Priority).
- **Genre-Vorschlagsliste:** Eine API-Abfrage, die alle existierenden Genres liefert, damit Nutzer aus bestehenden Genres wählen oder neue eingeben können (Combobox/Autocomplete).
- **Backend:** `PUT /api/songs/:id` muss Genre-Updates akzeptieren.

**Priorität:** Hoch

### 4.2 Songs im Projekt sortierbar und filterbar

**Ist-Zustand:** `ProjectSongManager` sortiert Songs nur alphabetisch nach Titel (`localeCompare`). Es gibt keine Filter- oder Sortieroptionen für den Nutzer.

**Soll-Zustand:**
- **Sortieroptionen:** Dropdown oder klickbare Spaltenköpfe mit: Titel (A-Z/Z-A), Difficulty, Priority, Genre.
- **Filteroptionen:** 
  - Text-Suchfeld zum Filtern nach Titel/Filename
  - Filter-Buttons oder Dropdowns für Difficulty (easy/medium/hard/expert) und Priority (1-4)
  - Genre-Filter
- **Darstellung als Tabelle:** Statt der aktuellen Listendarstellung eine `<table>` mit sortierbaren Spaltenköpfen (siehe auch 4.6).
- **Sortier- und Filterzustand** im URL-Query oder localStorage speichern, damit Einstellungen bei Navigation erhalten bleiben.

**Priorität:** Hoch

### 4.3 Letztes Import-Ergebnis persistent anzeigen

**Ist-Zustand:** `ImportView` zeigt Import-Ergebnisse nur in `lastImportResult` (reaktive Variable). Beim Verlassen der Seite oder Browser-Refresh gehen die Ergebnisse verloren.

**Soll-Zustand:**
- **Persistentes letztes Import-Ergebnis:** Backend speichert das letzte Import-Ergebnis (inkl. Änderungsdetails) und stellt es über einen API-Endpoint bereit (z.B. `GET /api/import/last-result`).
- **Beim Laden der Import-Seite** wird automatisch das letzte Ergebnis angezeigt.
- **Änderungsdetails hervorheben:** Für jeden Song mit `action: "updated"` die konkreten Änderungen anzeigen (z.B. „Titel geändert: Alt → Neu", „Genre hinzugefügt: Volksmusik"). Das `changes`-Array in `ImportResult` wird bereits unterstützt, muss aber prominent dargestellt werden.
- **Diff-Ansicht:** Geänderte Felder farblich hervorheben (grün = hinzugefügt, gelb = geändert, rot = entfernt).
- **Zeitstempel** des letzten Imports anzeigen.

**Priorität:** Hoch

### 4.4 Nicht mehr verfügbare Songs beim Import markieren

**Ist-Zustand:** Beim Import werden nur Songs verarbeitet, die als Dateien vorhanden sind. Songs, deren Datei im Import-Verzeichnis nicht mehr existiert, werden weder erkannt noch markiert.

**Soll-Zustand:**
- **Erkennung fehlender Dateien:** Beim Verzeichnis-Import prüft das Backend, welche in der Datenbank vorhandenen Songs (basierend auf `filename`) im Import-Verzeichnis nicht mehr als Datei existieren. Diese werden im Import-Ergebnis als `action: "missing"` oder `action: "deleted"` markiert.
- **Visuelle Markierung:** In der Import-Ergebnis-Liste: Fehlende Songs mit rotem Badge „Datei fehlt" und durchgestrichenem Titel anzeigen.
- **Projekt-Zuordnungen anzeigen:** Für fehlende Songs die Projekte auflisten, in denen sie verwendet werden, damit der Nutzer sofort sieht, welche Projekte betroffen sind.
- **Alternativ-Song vorschlagen / zuweisen:**
  - Button „Alternative zuweisen" pro betroffenem Projekt öffnet ein Modal.
  - Im Modal: Song-Suche (aus verfügbaren Songs), Auswahl und Bestätigung.
  - Backend-Aktion: Den fehlenden Song im Projekt durch den Alternativ-Song ersetzen (gleiche Difficulty/Priority/Comment übernehmen).
- **API-Erweiterung:** `ImportResult` um `status: "missing"` erweitern. Neuer Endpoint `PUT /api/projects/:id/songs/:songId/replace` zum Ersetzen eines Songs.

**Priorität:** Hoch

### 4.5 Projektliste beim Song-Zuordnen filterbar und sortierbar

**Ist-Zustand:** `AddToProjectModal` zeigt alle Projekte als einfache, unsortierte Liste. Bei vielen Projekten wird es unübersichtlich.

**Soll-Zustand:**
- **Suchfeld:** Textfilter über der Projektliste, der nach Titel und Short Name filtert.
- **Sortierung:** Alphabetisch nach Titel (Standard), alternativ nach Short Name oder zuletzt bearbeitet.
- **Bereits zugeordnete Projekte markieren:** Projekte, in denen der Song bereits enthalten ist, mit Badge „Bereits zugeordnet" anzeigen und ans Ende sortieren oder ausgrauen.
- **Gleiche Funktionalität in `AddSongModal`:** Dort gibt es eine Song-Liste – auch diese sollte filterbar und sortierbar sein (siehe 4.6).

**Priorität:** Mittel

### 4.6 Song-Liste als sortierbare/filterbare Tabelle

**Ist-Zustand:** `SongsView` zeigt Songs als Card-Grid (3 Spalten). Es gibt eine Suchleiste mit Toggle-Buttons (Title/Filename/Genre), aber keine Spalten-Sortierung und keine erweiterten Filter.

**Soll-Zustand:**
- **Tabellenansicht:** Umstellung von Card-Grid auf `<table>` mit folgenden Spalten:
  - Titel (sortierbar)
  - Dateiname (sortierbar)
  - Genre (sortierbar, filterbar per Dropdown)
  - Projekte (Badges, filterbar per Projekt-Dropdown)
  - Copyright
  - Aktionen (Preview, Edit, Delete)
- **Sortierbare Spaltenköpfe:** Klick auf Spaltenüberschrift sortiert aufsteigend/absteigend. Visueller Indikator (Pfeil ↑/↓) für aktive Sortierung.
- **Erweiterte Filter:**
  - Genre-Dropdown (Multiselect aus vorhandenen Genres)
  - Projekt-Filter (Songs eines bestimmten Projekts anzeigen)
  - „Ohne Projekt"-Filter (Songs, die keinem Projekt zugeordnet sind)
- **Paginierung:** Seitennavigation mit konfigurierbarer Seitengröße (25/50/100).
- **Spalten-Sichtbarkeit:** Optional: Nutzer kann Spalten ein-/ausblenden.
- **Toggle zwischen Tabelle und Card-Ansicht:** Für Nutzer, die die Card-Ansicht bevorzugen, einen View-Toggle (Tabelle/Cards) anbieten.

**Umsetzungshinweis:** Auf TanStack Table wird bewusst verzichtet – die Anforderungen (Sortierung, Filter, Paginierung) lassen sich mit plain Vue 3 (`computed`, `ref`, `.sort()`, `.filter()`, `.slice()`) einfach und ohne zusätzliche Abhängigkeit umsetzen. TanStack Table bringt eine steile Lernkurve und lohnt sich erst bei komplexen Szenarien (virtualisierte Zeilen bei 10.000+, Spalten-Resizing, Drag-Reorder), die hier nicht vorliegen.

**Priorität:** Hoch

### 4.7 Sticky Header

**Ist-Zustand:** `AppHeader` scrollt mit dem Seiteninhalt nach oben weg. Bei langen Listen (Songs, Projekt-Songs, Build-History) ist die Navigation nicht mehr sichtbar, ohne nach oben zu scrollen.

**Soll-Zustand:**
- **Header fixieren:** `AppHeader.vue` von `bg-white shadow-sm` auf `sticky top-0 z-40 bg-white shadow-sm` umstellen.
- **Content-Bereich anpassen:** Da der Header sticky ist, braucht `<main>` in `App.vue` kein zusätzliches Padding – `sticky` (im Gegensatz zu `fixed`) reserviert den Platz automatisch.
- **Scroll-Schatten:** Optional: Schatten nur anzeigen, wenn gescrollt wird (z.B. per `@scroll`-Event oder `IntersectionObserver`), um im oberen Zustand einen flacheren Look zu behalten.

**Priorität:** Mittel

---

## 5. Zusammenfassung der Top-Prioritäten

### Priorität Hoch

| # | Thema | Quelle |
|---|-------|--------|
| 1 | **Sticky Header** – Navigation immer sichtbar | 4.7 |
| 2 | **Breadcrumb-Navigation** – Orientierung auf Detail-Seiten | 2.1 |
| 3 | **Bestätigungsdialoge & Toast-Komponenten** – `alert()`/`confirm()` ersetzen | 2.2 |
| 4 | **Erfolgs-Feedback** – Toast nach Create/Update/Delete | 2.2 |
| 5 | **Delete-Implementierung** in `ProjectDetailView` fertigstellen | 2.4 |
| 6 | **Responsive Layout** für `ProjectSongManager` (zwei Zeilen) | 2.5 |
| 7 | **Song-Liste als sortierbare/filterbare Tabelle** | 4.6 |
| 8 | **Genre bearbeitbar** in Song und Projekt-Song | 4.1 |
| 9 | **Songs im Projekt sortierbar/filterbar** | 4.2 |
| 10 | **Letztes Import-Ergebnis persistent anzeigen** mit Änderungs-Diff | 4.3 |
| 11 | **Fehlende Songs beim Import erkennen** und Alternativen zuweisen | 4.4 |
| 12 | **Paginierung für Songs** | 2.3 |
| 13 | **Drag-and-Drop File Upload** für Import | 2.6 |

### Priorität Mittel

| # | Thema | Quelle |
|---|-------|--------|
| 14 | Active-Link-Erkennung für Subrouten | 2.1 |
| 15 | Globaler Loading-Indicator bei Seitenwechsel | 2.1 |
| 16 | Benutzerfreundliche Fehlertexte | 2.2 |
| 17 | Such-Filter standardmäßig alle Felder | 2.3 |
| 18 | Sortierung in Song-Liste | 2.3 |
| 19 | Song-Anzahl und Build-Status auf Projektkarte | 2.4 |
| 20 | Doppelter `onMounted` in ImportView zusammenführen | 2.6 |
| 21 | Fortschrittsbalken bei Verzeichnis-Import | 2.6 |
| 22 | ABC-Verzeichnis automatisch vorbelegen | 2.7 |
| 23 | Redundante Preview-Modals konsolidieren | 2.7 |
| 24 | Keyboard-Accessibility für Modals (Escape, Focus-Trapping) | 2.8 |
| 25 | Loading-Indicator vor Content / Skeleton-Loader | 2.9 |
| 26 | TanStack Query für alle Datenabfragen vereinheitlichen | 3 |
| 27 | Zentrales Fehler-Handling (Axios-Interceptor) | 3 |
| 28 | Projektliste beim Zuordnen filterbar/sortierbar | 4.5 |
