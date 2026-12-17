# Zupfmanager Platzhalter-Dokumentation

## Übersicht
Zupfmanager unterstützt verschiedene Platzhalter, die während der Verarbeitung durch tatsächliche Werte ersetzt werden. Diese können in verschiedenen Kontexten verwendet werden.

## Platzhalter in HTML-Vorlagen

### `#{PROJECT_TITLE}`
- **Beschreibung**: Wird durch den vollständigen Projektnamen ersetzt
- **Verwendung**: 
  ```html
  <h1>#{PROJECT_TITLE}</h1>
  ```

### `#{PROJECT_SHORT_NAME}`
- **Beschreibung**: Wird durch die Kurzbezeichnung des Projekts ersetzt
- **Verwendung**:
  ```html
  <h2>#{PROJECT_SHORT_NAME}</h2>
  ```

### `#{TOC_ENTRIES}`
- **Beschreibung**: Wird durch das generierte Inhaltsverzeichnis ersetzt
- **Verwendung**:
  ```html
  <div class="toc-entries">
  #{TOC_ENTRIES}
  </div>
  ```

## Platzhalter in ABC-Dateien

### `#{TOC_ENTRIES}`
- **Beschreibung**: Wird durch das ABC-formatierte Inhaltsverzeichnis ersetzt
- **Verwendung**:
  ```
  W:#{TOC_ENTRIES}
  ```
- **Veraltet**: 
  - `#{TOC}` (wird noch unterstützt, aber mit Warnung)
  - `{{TOC}}` (wird noch unterstützt, aber mit Warnung)

### `#{PROJECT_TITLE}`
- **Beschreibung**: Wird durch den Projektnamen ersetzt
- **Verwendung**: Kann in ABC-Texten verwendet werden

### `#{PROJECT_SHORT_NAME}`
- **Beschreibung**: Wird durch die Projekt-Kurzbezeichnung ersetzt
- **Verwendung**: Kann in ABC-Texten verwendet werden

## Platzhalter in der Projektkonfiguration (JSON)

### `#{PROJECT_TITLE}`
- **Beschreibung**: Wird durch den Projektnamen ersetzt
- **Verwendung**:
  ```json
  {
    "text": "Projekt: #{PROJECT_TITLE}"
  }
  ```

### `#{PROJECT_SHORT_NAME}`
- **Beschreibung**: Wird durch die Projekt-Kurzbezeichnung ersetzt
- **Verwendung**:
  ```json
  {
    "text": "Kürzel: #{PROJECT_SHORT_NAME}"
  }
  ```

### `#{the_index}`
- **Beschreibung**: Wird durch die laufende Nummer des Liedes (zweistellig) ersetzt
- **Verwendung**:
  ```json
  {
    "text": "Lied #{the_index}"
  }
  ```

### `#{sampleId}`
- **Beschreibung**: Wird durch eine eindeutige ID für das Projekt ersetzt
- **Verwendung**:
  ```json
  {
    "id": "song_#{sampleId}"
  }
  ```

## Hinweise zur Verwendung

1. **Groß-/Kleinschreibung**: Alle Platzhalter sind case-sensitive
2. **Verfügbarkeit**: Nicht alle Platzhalter sind in allen Kontexten verfügbar
3. **Escape-Zeichen**: Um die Platzhalter als Text zu verwenden, müssen sie mit einem Backslash (`\`) escaped werden
4. **Kombinationen**: Platzhalter können in Texten beliebig kombiniert werden

## Beispiele

### Beispiel 1: HTML-Template
```html
<div class="header">
    <h1>#{PROJECT_TITLE}</h1>
    <h2>#{PROJECT_SHORT_NAME}</h2>
</div>
```

### Beispiel 2: ABC-Template
```
X:1
T:Inhaltsverzeichnis
M:4/4
L:1/4
K:C
W:#{TOC}
```

### Beispiel 3: Projektkonfiguration
```json
{
  "notes": {
    "T01_number": {
      "text": "MBT 25-#{the_index}"
    },
    "T04_to_order": {
      "text": "Bestellung: #{PROJECT_SHORT_NAME} - #{PROJECT_TITLE}"
    }
  }
}
```
