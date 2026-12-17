<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const chapters = [
  ['start', 'Erste Notenmappe'],
  ['ordner', 'Starten und beenden'],
  ['import', 'ABC-Dateien importieren'],
  ['projekt', 'Stücke zusammenstellen'],
  ['liste', 'Stückliste als PDF'],
  ['druck', 'Noten drucken'],
  ['sicherung', 'Daten sichern'],
  ['hilfe', 'Probleme lösen'],
]
function printManual() {
  window.print()
}
</script>

<template>
  <div
    class="mx-auto max-w-6xl grid lg:grid-cols-[16rem_1fr] gap-8 items-start print:block"
    lang="de"
  >
    <nav aria-label="Kapitel" class="lg:sticky lg:top-44 print:hidden">
      <h2 class="text-sm font-semibold text-muted px-3 mb-3">Zupfmanager · 0.5</h2>
      <ol class="grid sm:grid-cols-2 lg:grid-cols-1 gap-1">
        <li v-for="([id, label], index) in chapters" :key="id">
          <RouterLink
            :to="'/handbuch#' + id"
            class="flex items-center gap-3 px-3 py-2 rounded-md text-sm hover:bg-elevated"
            :class="
              (route.hash || '#start') === '#' + id && 'bg-primary/10 text-primary font-semibold'
            "
          >
            <span class="font-mono text-xs">{{ String(index + 1).padStart(2, '0') }}</span
            >{{ label }}
          </RouterLink>
        </li>
      </ol>
    </nav>
    <article
      class="manual min-w-0 bg-default border border-default rounded-xl p-5 sm:p-10 print:p-0 print:border-0"
    >
      <div class="flex flex-wrap justify-between items-center gap-3">
        <h1 class="text-3xl tracking-tight font-bold text-highlighted">Handbuch</h1>
        <UButton
          class="print:hidden"
          color="neutral"
          variant="outline"
          icon="i-lucide-printer"
          @click="printManual"
          >Drucken / PDF</UButton
        >
      </div>
      <p class="text-lg text-toned">Von der ersten ABC-Datei zur druckfertigen Notenmappe</p>
      <section id="start">
        <h2>Die erste Notenmappe</h2>
        <p>
          Für die erste Probe genügen ein leerer Arbeitsordner und ein Stück. Lege darin einen
          Unterordner <code>Quellen</code> an und speichere dort eine ABC-Datei. Zum Ausprobieren
          kannst du diesen Text als <code>probe.abc</code> im reinen Textformat speichern.
        </p>
        <pre>
X:1
T:Kleine Probe
M:4/4
L:1/4
K:C
C D E F | G2 G2 | F E D2 | C4 |]</pre
        >
        <ol>
          <li>
            Öffne den Arbeitsordner mit Zupfmanager. Das Ordnersymbol oben zeigt dir, wo du
            arbeitest.
          </li>
          <li>
            Gib unter <RouterLink to="/import">Import</RouterLink> den vollständigen Pfad zu
            <code>Quellen</code> ein und wähle <b>Import Directory</b>.
          </li>
          <li>
            Wähle <RouterLink to="/projects?create=1">Projects → Create Project</RouterLink>.
            Verwende „Frühjahrsprobe“ als Titel und <code>Probe</code> als Kurzname. Lass die
            Standardkonfiguration aktiviert und klicke auf <b>Create</b>.
          </li>
          <li>
            Öffne das Projekt, wähle <b>Add Song</b>, klicke auf „Kleine Probe“ und bestätige mit
            <b>Add Song</b>.
          </li>
          <li>
            Wähle unter <b>Project Build</b> die Schaltfläche <b>Start Build</b>. Prüfe die Quelle
            und verwende <code>Probe</code> als Ausgabeordner. Bestätige mit <b>Start Build</b>.
          </li>
        </ol>
        <p>
          Nach erfolgreichem Abschluss findest du die einzelnen Notenblätter in
          <code>Probe/pdf</code> und die Druckausgabe in <code>Probe/druckdateien</code>.
        </p>
      </section>
      <section id="ordner">
        <h2>Starten und beenden</h2>
        <p>
          Ein Arbeitsordner enthält die Datenbank <code>zupfmanager.db</code>. Darin verwaltest du
          mehrere Projekte, die sich einen Bestand an Stücken teilen. Beim ersten Start in einem
          leeren Ordner legt Zupfmanager eine neue Datenbank an.
        </p>
        <p>
          <b>Auf dem Mac</b> klickst du mit der rechten Maustaste auf den Arbeitsordner und wählst
          <b>Schnellaktionen → Zupfmanager starten</b>. Erlaube bei Bedarf die Steuerung von
          Terminal. Der Browser öffnet sich automatisch.
        </p>
        <p>
          Für denselben Ordner wird der laufende Server wiederverwendet. Andere Ordner bekommen
          jeweils einen eigenen freien Port ab 18765. Auch wenn ein Port wieder frei wird, behält
          jeder laufende Server seine Adresse.
        </p>
        <p>
          <b>Im Terminal</b> kannst du im gewünschten Ordner <code>zupfmanager finder</code> oder
          <code>zupfmanager ui</code> aufrufen. Für einen festen Port nutze
          <code>zupfmanager api --port 8080</code> und öffne <code>http://127.0.0.1:8080</code> im
          Browser.
        </p>
        <p>
          <b>Verbundene Tabs</b> findest du oben am Personensymbol. Die Zahl zählt offene Tabs und
          Fenster dieses Servers. Klicke darauf, um Browser, Ansicht und Sichtbarkeit zu sehen.
          „Dieser Tab“ markiert dein Fenster. Über „Name für diesen Tab“ kannst du einen
          Anzeigenamen vergeben. Der Name ist freiwillig und wird beim Neuladen oder Schließen
          verworfen. Die Anzeige zählt Verbindungen und kann keine Personen identifizieren.
        </p>
        <p>
          <b>Zum Beenden</b> klicke oben auf das Ein/Aus-Symbol <b>Server stoppen</b>. Prüfe den
          Ordner im Dialog und bestätige. Alle Tabs dieses Ordners verlieren die Verbindung. Bei
          einem laufenden Build warte bis zum Abschluss. Ein geschlossener Tab allein lässt den
          Server weiterlaufen.
        </p>
      </section>
      <section id="import">
        <h2>ABC-Dateien importieren</h2>
        <p>
          Markiere die Datei oder den Ordner im Finder und kopiere den Pfad mit <kbd>⌥ ⌘ C</kbd>.
          Füge ihn ohne Anführungszeichen in <RouterLink to="/import">Import</RouterLink> ein.
        </p>
        <ul>
          <li><b>Import File</b> liest eine einzelne Datei über <b>File Path</b>.</li>
          <li>
            <b>Import Directory</b> liest Dateien mit der Endung <code>.abc</code> direkt im
            angegebenen Verzeichnis. Unterordner musst du getrennt importieren.
          </li>
          <li>
            <b>Re-import from Last Path</b> liest den zuletzt gewählten Ordner erneut. Kontrolliere
            vorher den angezeigten Pfad.
          </li>
        </ul>
        <p>
          Zupfmanager erkennt Stücke am Dateinamen. Verwende eindeutige Namen. Ein erneuter Import
          aktualisiert den Titel aus <code>T:</code> und übernimmt vorhandene Angaben wie
          <code>Z:genre</code> und <code>Z:copyright</code>. Bewahre die Originaldateien auf, denn
          der Notensatz liest sie erneut.
        </p>
        <p>
          <b>Missing</b> bedeutet, dass ein bekanntes Stück im gerade eingelesenen Ordner fehlt. Das
          kann bei mehreren Quellordnern beabsichtigt sein. Prüfe den Dateinamen und den Pfad, bevor
          du Einträge entfernst.
        </p>
      </section>
      <section id="projekt">
        <h2>Stücke zusammenstellen</h2>
        <p>
          Über <RouterLink to="/songs">Songs</RouterLink> findest du Stücke nach Titel, Dateiname
          oder Genre. Öffne ein Stück und wähle <b>Add to Project</b>. Du kannst auch direkt im
          Projekt über <b>Add Song</b> suchen.
        </p>
        <p>
          <b>Difficulty</b> beschreibt den Schwierigkeitsgrad. Mit <b>Priority</b> bestimmst du,
          welche Stücke in die Notenmappe kommen. Ein Kommentar unter <b>Edit</b> kann etwa an eine
          besondere Besetzung erinnern. <b>Remove</b> löst die Zuordnung zum Projekt. Das Stück
          bleibt im Bestand.
        </p>
        <p>
          Unter <b>Configuration</b> kannst du die Zupfnoter-Einstellungen des Projekts als JSON
          bearbeiten. Sichere den bisherigen Text vor dem Ändern. Prüfe die Eingabe und wähle
          <b>Save Configuration</b>. Teste Änderungen zunächst mit einem Stück.
        </p>
      </section>
      <section id="liste">
        <h2>Stückliste als PDF</h2>
        <p>
          Filtere unter <b>Songs in Project</b> beispielsweise nach Genre und Schwierigkeit. Klicke
          auf einen Spaltenkopf zum Sortieren. Die Anzeige unter den Filtern nennt die Anzahl der
          ausgewählten Stücke.
        </p>
        <p>
          <b>Export PDF</b> öffnet die sichtbare, sortierte Tabelle mit den aktiven Filtern im
          Querformat. Speichere oder drucke sie im Browser. Für eine vollständige Liste klicke
          vorher auf <b>Clear filters</b>. Für die eigentlichen Notenblätter verwendest du
          <b>Start Build</b>.
        </p>
      </section>
      <section id="druck">
        <h2>Noten drucken</h2>
        <p>
          Öffne das gewünschte Projekt unter <RouterLink to="/projects">Projects</RouterLink> und
          wähle <b>Start Build</b>. Unter <b>ABC File Directory</b> muss der vollständige Pfad zu
          den Originalen stehen. Das Feld <b>Output Directory</b> schlägt den Kurznamen des Projekts
          vor.
        </p>
        <aside>
          <b>Eigener Ausgabeordner erforderlich.</b> Beim Build löscht Zupfmanager die bisherigen
          Unterordner <code>abc</code>, <code>pdf</code>, <code>log</code>,
          <code>druckdateien</code> und <code>referenz</code> im Ausgabeordner. Halte Originale und
          Sicherungen außerhalb dieser Ordner.
        </aside>
        <p>
          Mit <b>Priority Threshold</b> legst du die Auswahl für den Druck fest. Die Tabellenfilter
          haben darauf keinen Einfluss.
        </p>
        <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1">
          <dt>1</dt>
          <dd>Nur Stücke mit höchster Priorität 1</dd>
          <dt>2</dt>
          <dd>Prioritäten 1 und 2</dd>
          <dt>3</dt>
          <dd>Prioritäten 1 bis 3</dd>
          <dt>4</dt>
          <dd>Alle Stücke</dd>
        </dl>
        <p>
          Wähle unter <b>Print format</b> das Papierformat. <b>A3</b> ist voreingestellt.
          <b>A4</b> teilt große Blätter auf mehrere Seiten auf. <b>A3 + A4</b> erzeugt beide
          Varianten. Das Format gilt auch für das ABC-Inhaltsverzeichnis. Die HTML-Druckausgabe hat
          ein eigenes Seitenlayout.
        </p>
        <p>
          Prüfe <b>Build Summary</b> und bestätige mit <b>Start Build</b>. Unter
          <b>Build History</b> siehst du den Fortschritt und eventuelle Fehler. Überprüfe vor dem
          Druck ein Blatt und das Inhaltsverzeichnis. Die Vorlage liegt unter
          <code>tpl/999_inhaltsverzeichnis_template.abc</code> im Projektordner.
        </p>
      </section>
      <section id="sicherung">
        <h2>Daten sichern und umziehen</h2>
        <p>
          Warte das Ende aller Builds ab und stoppe den Server. Kopiere den gesamten Arbeitsordner
          einschließlich <code>zupfmanager.db</code> und der Projektvorlagen. Sichere externe
          ABC-Quellordner separat.
        </p>
        <p>
          Öffne die Kopie in einem eigenen Ordner. Prüfe Stücke und Projekte. Passe nach einem Umzug
          die absoluten Pfade unter <b>Projects → Edit → ABC Files Directory</b> und im Build-Dialog
          an. Ein neuer Probe-Build sollte in einen eigenen leeren Ausgabeordner schreiben.
        </p>
      </section>
      <section id="hilfe">
        <h2>Probleme lösen</h2>
        <h3>Das Dashboard ist leer</h3>
        <p>
          Klicke oben auf das Ordnersymbol. Liegt dort die erwartete Datenbank? Öffne bei Bedarf den
          ursprünglichen Arbeitsordner über den Finder.
        </p>
        <h3>Die Schnellaktion fehlt oder der Browser öffnet sich nicht</h3>
        <p>
          Wähle den Ordner selbst aus. Prüfe unter <b>Schnellaktionen → Anpassen</b>, ob die Aktion
          aktiv ist. Alternativ starte im Arbeitsordner <code>zupfmanager finder</code> und öffne
          die im Terminal angezeigte Adresse.
        </p>
        <h3>Eine Datei fehlt oder die Auswahl ist leer</h3>
        <p>
          Vergleiche den Dateinamen unter <b>Songs</b> mit der Datei im ABC-Quellordner. Prüfe die
          Stücke im Projekt und wähle zum Testen Prioritätsgrenze 4.
        </p>
        <h3>Es entsteht kein PDF</h3>
        <p>
          Erlaube für die Stückliste Pop-ups für die lokale Adresse. Für den Notensatz muss
          <code>node --version</code> im Terminal Version 22 oder neuer anzeigen. Für die
          HTML-Druckausgabe brauchst du Chrome oder Chromium. Prüfe die Meldung in
          <b>Build History</b>.
        </p>
      </section>
    </article>
  </div>
</template>

<style scoped>
.manual {
  line-height: 1.7;
  overflow-wrap: anywhere;
}
section {
  margin-top: 2rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--ui-border);
}
h2,
h3,
dt,
b {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
article h2 {
  font-size: 1.35rem;
  letter-spacing: -0.02em;
}
h3 {
  margin-top: 1.25rem;
}
p,
ul,
ol,
dl,
pre,
aside {
  margin-top: 0.8rem;
}
article ol,
article ul {
  padding-left: 1.5rem;
  list-style: decimal;
}
article ul {
  list-style: disc;
}
li + li {
  margin-top: 0.35rem;
}
article a {
  color: var(--ui-primary);
  text-decoration: underline;
  text-underline-offset: 0.15em;
}
code,
pre,
kbd {
  border-radius: 0.35rem;
  background: var(--ui-bg-muted);
  padding: 0.12em 0.3em;
  font-size: 0.92em;
}
pre,
aside {
  padding: 1rem;
  white-space: pre-wrap;
}
aside {
  border-left: 3px solid #d97706;
  background: #fffbeb;
}
@media print {
  .manual {
    font-size: 10.5pt;
    line-height: 1.45;
    color: black;
  }
  section {
    margin-top: 1rem;
    padding-top: 0.5rem;
  }
  h2,
  h3 {
    break-after: avoid;
  }
  p,
  li,
  pre,
  dl,
  aside {
    break-inside: avoid;
  }
}
</style>
