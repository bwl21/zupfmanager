package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bwl21/zupfmanager/internal/ent"
	"github.com/bwl21/zupfmanager/internal/ent/projectsong"
	"github.com/bwl21/zupfmanager/internal/htmlpdf"
	"github.com/bwl21/zupfmanager/internal/zupfnoter"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	pdfcpuModel "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"golang.org/x/sync/errgroup"
)

const (
	DefaultBuildFormat    = "A3"
	zupfnoterConfigString = "%%%%zupfnoter.config"
	zupfnoterTOCTimeout   = 2 * time.Minute
)

// ProgressCallback is a function type for progress updates
type ProgressCallback func(progress int, message string)

// ExecuteProjectBuild performs the actual project build logic
func (s *projectService) ExecuteProjectBuild(ctx context.Context, req BuildProjectRequest) error {
	return s.ExecuteProjectBuildWithProgress(ctx, req, nil)
}

// ExecuteProjectBuildWithProgress performs the actual project build logic with progress updates
func (s *projectService) ExecuteProjectBuildWithProgress(ctx context.Context, req BuildProjectRequest, progressCallback ProgressCallback) error {
	if err := ValidateBuildProjectRequest(req); err != nil {
		return err
	}
	if req.Format == "" {
		req.Format = DefaultBuildFormat
	}
	// Get the project first
	project, err := s.db.Project.Get(ctx, req.ProjectID)
	if err != nil {
		return fmt.Errorf("failed to get project: %w", err)
	}

	// Then query the project songs separately with the priority filter (like the working version)
	projectSongs, err := s.db.ProjectSong.Query().
		Where(
			projectsong.And(
				projectsong.ProjectID(req.ProjectID),
				projectsong.PriorityLTE(req.PriorityThreshold),
			),
		).
		WithSong().
		WithProject().
		Order(ent.Asc("priority")).
		All(ctx)
	if err != nil {
		return fmt.Errorf("failed to query project songs: %w", err)
	}

	if len(projectSongs) == 0 {
		return fmt.Errorf("no songs selected with priority threshold %d. Add songs or choose 4 (All songs)", req.PriorityThreshold)
	}
	// Attach the songs to the project for compatibility with the rest of the code
	project.Edges.ProjectSongs = projectSongs

	return s.buildProject(ctx, req, project, progressCallback)
}

func (s *projectService) buildProject(ctx context.Context, req BuildProjectRequest, project *ent.Project, progressCallback ProgressCallback) error {
	outputDir := req.OutputDir
	updateProgress := func(progress int, message string) {
		if progressCallback != nil {
			progressCallback(progress, message)
		}
	}

	updateProgress(15, "Preparing directories")

	// Remove existing directories
	for _, dir := range []string{"pdf", "abc", "log", "druckdateien", "referenz"} {
		if err := os.RemoveAll(filepath.Join(outputDir, dir)); err != nil {
			slog.Error("Failed to remove directory", "directory", dir, "error", err)
			return fmt.Errorf("failed to remove directory %s: %w", dir, err)
		}
	}

	// Create base directories
	dirs := []string{
		outputDir,
		filepath.Join(outputDir, "pdf"),
		filepath.Join(outputDir, "abc"),
		filepath.Join(outputDir, "log"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			slog.Error("Failed to create directory", "directory", dir, "error", err)
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create druckdateien directory
	druckdateienDir := filepath.Join(outputDir, "druckdateien")
	_ = os.MkdirAll(druckdateienDir, 0755)

	// Create target directories based on folder patterns
	folderPatterns := s.getFolderPatterns(project)
	folderSet := make(map[string]bool)
	for _, folder := range folderPatterns {
		if !folderSet[folder] {
			targetDir := filepath.Join(druckdateienDir, folder)
			_ = os.MkdirAll(targetDir, 0755)
			folderSet[folder] = true
		}
	}

	buildCtx := ctx
	eg, songCtx := errgroup.WithContext(ctx)
	eg.SetLimit(5)

	projectSongs := project.Edges.ProjectSongs
	slog.Info("Project songs loaded", "count", len(projectSongs))
	updateProgress(25, fmt.Sprintf("Building %d songs", len(projectSongs)))

	// Ensure all songs are loaded
	for _, ps := range projectSongs {
		if ps.Edges.Song == nil {
			return fmt.Errorf("song not loaded for project song %d", ps.ID)
		}
	}

	// Sort the songs by title
	sort.Slice(projectSongs, func(i, j int) bool {
		return strings.ToLower(projectSongs[i].Edges.Song.Title) < strings.ToLower(projectSongs[j].Edges.Song.Title)
	})

	// Track completed songs for progress
	var progressMu sync.Mutex
	completedSongs := 0
	totalSongs := len(projectSongs)

	for id, song := range projectSongs {
		song := song
		songIndex := id
		eg.Go(func() error {
			err := s.buildSong(songCtx, req, songIndex+1, song, project)
			if err == nil {
				progressMu.Lock()
				defer progressMu.Unlock()
				completedSongs++
				// Progress from 25% to 70% based on song completion
				progress := 25 + (completedSongs * 45 / totalSongs)
				updateProgress(progress, fmt.Sprintf("Built song %d/%d: %s", completedSongs, totalSongs, song.Edges.Song.Title))
			}
			return err
		})
	}
	err := eg.Wait()
	if err != nil {
		return fmt.Errorf("song build failed: %w", err)
	}

	updateProgress(80, "Creating table of contents")
	if err := s.createToc(buildCtx, project, projectSongs, req); err != nil {
		return fmt.Errorf("failed to create table of contents: %w", err)
	}

	updateProgress(82, "Creating HTML table of contents")
	slog.Info("Starting HTML table of contents creation", "project", project.ShortName, "songs", len(projectSongs))
	if err := s.createHTMLToc(buildCtx, project, projectSongs, outputDir); err != nil {
		slog.Error("Failed to create HTML table of contents", "error", err)
		return fmt.Errorf("failed to create HTML table of contents: %w", err)
	}
	slog.Info("HTML table of contents creation completed")

	updateProgress(85, "Merging PDF files")
	// Get folder patterns from project config or use defaults
	folderPatterns = s.getFolderPatterns(project)

	// Get unique target folders
	folderSet = make(map[string]bool)
	for _, targetFolder := range folderPatterns {
		folderSet[targetFolder] = true
	}

	// Always include 'noten' folder for HTML PDFs (including TOC)
	folderSet["noten"] = true

	// Merge PDFs for each target folder
	for folder := range folderSet {
		sourceDir := filepath.Join(outputDir, "druckdateien", folder)
		// Add project short name to the output filename
		destFile := filepath.Join(outputDir, "druckdateien", fmt.Sprintf("%s_%s.pdf", project.ShortName, folder))

		slog.Info("Merging PDFs for folder", "folder", folder, "source", sourceDir, "dest", destFile)

		err = s.mergePDFs(sourceDir, destFile)
		if err != nil {
			return fmt.Errorf("failed to merge PDFs in %s directory: %w", folder, err)
		}
	}

	return nil
}

// Rest of the helper functions...
// (I'll add them in the next step to keep this manageable)

func (s *projectService) createToc(ctx context.Context, project *ent.Project, projectSongs []*ent.ProjectSong, req BuildProjectRequest) error {
	outputDir := req.OutputDir
	templateFile := filepath.Join(project.ShortName, "tpl", "999_inhaltsverzeichnis_template.abc")
	toctemplateBytes, err := os.ReadFile(templateFile)
	if err != nil {
		slog.Warn("failed to read template file, using default", "path", templateFile, "error", err)
		defaultTemplateFile := "x/MBT-2025/999_inhaltsverzeichnis_template.abc"
		toctemplateBytes, err = os.ReadFile(defaultTemplateFile)
		if err != nil {
			slog.Warn("failed to read default template file, using built-in template", "path", defaultTemplateFile, "error", err)
			toctemplateBytes = []byte(defaultTocTemplate)
		} else {
			slog.Warn("using default template file", "path", defaultTemplateFile)
		}
	}
	template := strings.NewReplacer("#{PROJECT_SHORT_NAME}", project.ShortName, "#{PROJECT_TITLE}", project.Title).Replace(string(toctemplateBytes))
	toctemplate, err := renderTocABC(template, projectSongs)
	if err != nil {
		return err
	}

	tocSongFilename := "00_inhaltsverzeichnis.abc"
	err = os.WriteFile(filepath.Join(outputDir, "abc", tocSongFilename), []byte(toctemplate), 0644)
	if err != nil {
		return fmt.Errorf("failed to write toc file: %w", err)
	}

	tocCtx, cancel := context.WithTimeout(ctx, zupfnoterTOCTimeout)
	defer cancel()
	return s.renderABC(tocCtx, project, req, tocSongFilename, 0, nil, "")
}

func (s *projectService) createHTMLToc(ctx context.Context, project *ent.Project, projectSongs []*ent.ProjectSong, outputDir string) error {
	slog.Info("createHTMLToc called", "project", project.ShortName, "outputDir", outputDir, "songCount", len(projectSongs))

	// Create HTML table of contents using built-in template
	htmlContent := s.generateHTMLTocContent(project, projectSongs)

	// Write HTML file
	htmlTocFilename := "00_inhaltsverzeichnis.html"
	htmlTocPath := filepath.Join(outputDir, "html", htmlTocFilename)
	htmlDir := filepath.Join(outputDir, "html")

	slog.Info("Creating HTML directory", "path", htmlDir)
	err := os.MkdirAll(htmlDir, 0755)
	if err != nil {
		slog.Error("Failed to create HTML directory", "path", htmlDir, "error", err)
		return fmt.Errorf("failed to create HTML directory: %w", err)
	}

	slog.Info("Writing HTML TOC file", "path", htmlTocPath, "size", len(htmlContent))
	err = os.WriteFile(htmlTocPath, []byte(htmlContent), 0644)
	if err != nil {
		slog.Error("Failed to write HTML TOC file", "path", htmlTocPath, "error", err)
		return fmt.Errorf("failed to write HTML TOC file: %w", err)
	}

	// Verify file was created
	if _, err := os.Stat(htmlTocPath); err != nil {
		slog.Error("HTML TOC file verification failed", "path", htmlTocPath, "error", err)
		return fmt.Errorf("HTML TOC file verification failed: %w", err)
	}
	slog.Info("HTML TOC file created successfully", "path", htmlTocPath)

	// Convert HTML to PDF using the HTML to PDF converter (if available)
	converter := htmlpdf.NewChromeDPConverter()
	defer converter.Close()

	// Ensure we have an absolute path for the HTML file
	absHTMLPath, err := filepath.Abs(htmlTocPath)
	if err != nil {
		slog.Error("Failed to get absolute path for HTML TOC", "path", htmlTocPath, "error", err)
		return fmt.Errorf("failed to get absolute path for HTML TOC: %w", err)
	}

	// Ensure we have an absolute path for the output PDF
	absOutputPath, err := filepath.Abs(filepath.Join(outputDir, "pdf", "00_inhaltsverzeichnis_noten.pdf"))
	if err != nil {
		slog.Error("Failed to get absolute path for PDF output", "error", err)
		return fmt.Errorf("failed to get absolute path for PDF output: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(absOutputPath), 0755); err != nil {
		return fmt.Errorf("create TOC PDF directory: %w", err)
	}

	request := &htmlpdf.ConversionRequest{
		HTMLFilePath: absHTMLPath,
		OutputPath:   absOutputPath,
		SongIndex:    0, // TOC doesn't need page number
		Project:      project,
		DOMInjectors: []htmlpdf.DOMInjector{
			// No page number injection for TOC
			htmlpdf.NewTextCleanupInjector(),
		},
	}

	slog.Info("Converting HTML TOC to PDF", "htmlPath", absHTMLPath, "outputPath", absOutputPath)

	_, err = converter.ConvertToPDF(ctx, request)
	if err != nil {
		slog.Warn("failed to convert HTML TOC to PDF (Chrome not available?)", "error", err)
		// Continue without PDF conversion - HTML file is still created
	} else {
		// Distribute the HTML TOC PDF to the noten directory only if conversion succeeded
		err = s.distributeHTMLPDF(project, "00_inhaltsverzeichnis.html", outputDir, 0)
		if err != nil {
			return fmt.Errorf("failed to distribute HTML TOC output: %w", err)
		}
	}

	slog.Info("created HTML table of contents", "file", htmlTocFilename)
	return nil
}

// generateHTMLTocContent creates the HTML content for the table of contents
// This uses a built-in template that can later be made configurable
func (s *projectService) generateHTMLTocContent(project *ent.Project, projectSongs []*ent.ProjectSong) string {
	// Try to load custom template first, fall back to built-in template
	templateContent := s.getHTMLTocTemplate(project)

	// Generate table of contents entries
	var tocEntries strings.Builder
	for id, song := range projectSongs {
		songinfo := ""
		if song.Edges.Song.Tocinfo != "" {
			songinfo = " - " + song.Edges.Song.Tocinfo
		}
		tocEntries.WriteString(fmt.Sprintf(`
        <p class="toc-entry">
            <span class="toc-number">%02d</span>
            <span class="toc-title">%s%s</span>
        </p>`, id+1, song.Edges.Song.Title, songinfo))
	}

	// Replace placeholders in template
	slog.Debug("Replacing placeholders in TOC template",
		"project_title", project.Title,
		"project_short_name", project.ShortName,
		"has_toc_entries", strings.Contains(templateContent, "#{TOC_ENTRIES}"),
	)

	templateContent = strings.NewReplacer("{{TOC_ENTRIES}}", "#{TOC_ENTRIES}", "{{PROJECT_TITLE}}", "#{PROJECT_TITLE}", "{{PROJECT_SHORT_NAME}}", "#{PROJECT_SHORT_NAME}").Replace(templateContent)
	htmlContent := strings.Replace(templateContent, "#{TOC_ENTRIES}", tocEntries.String(), 1)
	htmlContent = strings.ReplaceAll(htmlContent, "#{PROJECT_TITLE}", project.Title)
	htmlContent = strings.ReplaceAll(htmlContent, "#{PROJECT_SHORT_NAME}", project.ShortName)

	// Debug log the final HTML content (first 200 chars to avoid huge logs)
	slog.Debug("After placeholder replacement",
		"html_start", safeSubstring(htmlContent, 0, 200),
	)

	return htmlContent
}

// safeSubstring returns a substring of s from start to end, handling out of bounds cases
func safeSubstring(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	if start >= end {
		return ""
	}
	return s[start:end]
}

// getHTMLTocTemplate returns the HTML template for table of contents
// First tries to load from project-specific file, then falls back to built-in template
func (s *projectService) getHTMLTocTemplate(project *ent.Project) string {
	// Try project-specific template
	templateFile := filepath.Join(project.ShortName, "tpl", "999_inhaltsverzeichnis_template.html")
	if templateBytes, err := os.ReadFile(templateFile); err == nil {
		slog.Info("using project-specific HTML TOC template", "path", templateFile)
		return string(templateBytes)
	}

	// Try default template
	defaultTemplateFile := "x/MBT-2025/999_inhaltsverzeichnis_template.html"
	if templateBytes, err := os.ReadFile(defaultTemplateFile); err == nil {
		slog.Info("using default HTML TOC template", "path", defaultTemplateFile)
		return string(templateBytes)
	}

	// Use built-in template as fallback
	slog.Info("using built-in HTML TOC template")
	return s.getBuiltInHTMLTocTemplate()
}

// getBuiltInHTMLTocTemplate returns the built-in HTML template for _noten table of contents
func (s *projectService) getBuiltInHTMLTocTemplate() string {
	return `<!DOCTYPE html>
<html lang="de">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Inhaltsverzeichnis - #{PROJECT_TITLE}</title>
    <style>
        @page {
            size: A4;
            margin: 2cm;
        }
        
        body {
            font-family: "Arial", sans-serif;
            font-size: 12pt;
            line-height: 1.4;
            margin: 0;
            padding: 0;
            color: #000;
        }
        
        .header {
            text-align: center;
            margin-bottom: 1cm;
            padding-bottom: 1cm;
        }
        
        .header h1 {
            font-size: 24pt;
            font-family: "Arial", sans-serif;
            font-weight: bold;
            margin: 0 0 0.5cm 0;
        }
        
        .header .subtitle {
            font-size: 14pt;
            font-style: italic;
            font-family: "Arial", sans-serif;
            margin: 0;
        }
        
        .toc-entries {
            margin: 1cm 0;
            font-size: 11pt;
            line-height: 1.6;
        }
        
        .toc-entry {
            margin: 0.3em 0;
            page-break-inside: avoid;
        }
        
        .toc-number {
            display: inline-block;
            width: 2em;
            margin-right: 0.5em;
            font-variant-numeric: tabular-nums;
            text-align: center;
            font-weight: bold;
        }
        
        .toc-title {
            font-weight: bold;
            min-width: 200pt;
        }
        
        .toc-info {
            font-style: italic;
            color: #666;
            width: 150pt;
        }
        
        .footer {
            margin-top: 2cm;
            padding-top: 1cm;
            font-family: arial sans-serif;
            text-align: center;
            font-size: 10pt;
        }
        
        /* Print-specific styles */
        @media print {
            body {
                -webkit-print-color-adjust: exact;
                print-color-adjust: exact;
            }
            
            .toc-table {
                page-break-inside: avoid;
            }
            
            .toc-entry {
                page-break-inside: avoid;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>#{PROJECT_TITLE}</h1>
        <h2>#{PROJECT_SHORT_NAME}</h2>
    </div>
    
    <div class="toc-entries">
#{TOC_ENTRIES}
    </div>
</body>
</html>`
}

func (s *projectService) buildSong(ctx context.Context, req BuildProjectRequest, songIndex int, song *ent.ProjectSong, project *ent.Project) error {
	abcFileDir, outputDir := req.AbcFileDir, req.OutputDir
	slog.Info("building song", "song", song.Edges.Song.Title)

	abcFile, err := os.ReadFile(filepath.Join(abcFileDir, song.Edges.Song.Filename))
	if err != nil {
		return fmt.Errorf("failed to read ABC file: %w", err)
	}

	// The TS CLI overlays project values on the embedded song config.
	// Keep manager-specific settings out of the renderer.
	config := make(map[string]any)
	for k, v := range project.Config {
		if k != "folderPatterns" {
			config[k] = v
		}
	}
	projectConfigBytes, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal project config: %w", err)
	}
	// Substitute JSON string contents without breaking quotes in project titles.
	quoted := func(value string) string {
		data, _ := json.Marshal(value)
		return string(data[1 : len(data)-1])
	}
	fc := []byte(strings.NewReplacer(
		"#{PREFIX}", quoted(project.ShortName),
		"#{PROJECT_SHORT_NAME}", quoted(project.ShortName),
		"#{PROJECT_TITLE}", quoted(project.Title),
		"#{the_index}", fmt.Sprintf("%02d", songIndex),
		"#{sampleId}", quoted(req.SampleID),
	).Replace(string(projectConfigBytes)))

	name := filepath.Base(song.Edges.Song.Filename)
	input := filepath.Join(outputDir, "abc", name)
	if err := os.WriteFile(input, renderableABC(abcFile, name), 0644); err != nil {
		return fmt.Errorf("write ABC copy: %w", err)
	}
	if err := s.renderABC(ctx, project, req, name, songIndex, fc, song.Edges.Song.Copyright); err != nil {
		return err
	}

	// HTML-zu-PDF Konvertierung (optional)
	err = s.buildSongHTML(ctx, abcFileDir, outputDir, songIndex, song, project)
	if err != nil {
		// Log error but don't fail the whole build for HTML conversion
		slog.Warn("HTML to PDF conversion failed", "song", song.Edges.Song.Title, "error", err)
	} else if owner := song.Edges.Song.Copyright; owner != "" {
		pdf := filepath.Join(outputDir, "pdf", strings.TrimSuffix(name, ".abc")+"_noten.pdf")
		if _, err := os.Stat(pdf); err == nil {
			return s.copyReference(outputDir, owner, pdf)
		}
	}

	return nil
}

// buildSongHTML handles the HTML to PDF conversion (new functionality)
func (s *projectService) buildSongHTML(ctx context.Context, abcFileDir, outputDir string, songIndex int, song *ent.ProjectSong, project *ent.Project) error {
	// 1. Check if HTML file exists
	htmlFilename := strings.TrimSuffix(song.Edges.Song.Filename, ".abc") + ".html"
	htmlPath := filepath.Join(abcFileDir, htmlFilename)

	if _, err := os.Stat(htmlPath); os.IsNotExist(err) {
		slog.Debug("no HTML file found for song", "song", song.Edges.Song.Title, "expected", htmlFilename)
		return nil // No error, HTML is optional
	}

	// 2. Create HTML to PDF converter with DOM injectors
	converter := htmlpdf.NewChromeDPConverter(
		htmlpdf.NewTextCleanupInjector("#vb"),         // Remove <text>#vb</text> elements
		htmlpdf.NewPageNumberInjector("bottom-right"), // Add page number
	)
	defer converter.Close()

	// 3. Determine output path (same name as ABC file with '_noten.pdf' suffix)
	abcBasename := strings.TrimSuffix(song.Edges.Song.Filename, ".abc")
	pdfFilename := abcBasename + "_noten.pdf"
	outputPath := filepath.Join(outputDir, "pdf", pdfFilename)

	// 4. Perform conversion (original HTML remains unchanged)
	request := &htmlpdf.ConversionRequest{
		HTMLFilePath: htmlPath, // Direct from Zupfnoter-generated HTML file
		OutputPath:   outputPath,
		SongIndex:    songIndex,
		Song:         song,
		Project:      project, // Add project for page number prefix
	}

	result, err := converter.ConvertToPDF(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to convert HTML to PDF for %s: %w", song.Edges.Song.Title, err)
	}

	slog.Info("HTML to PDF conversion completed",
		"song", song.Edges.Song.Title,
		"output", result.OutputPath,
		"filename", pdfFilename,
		"duration", result.Duration,
		"size", result.FileSize)

	// 5. Distribute PDF to print directories (analogous to ABC PDFs)
	return s.distributeHTMLPDF(project, htmlFilename, outputDir, songIndex)
}

// distributeHTMLPDF distributes HTML-generated PDFs to appropriate directories
func (s *projectService) distributeHTMLPDF(project *ent.Project, htmlFilename string, outputDir string, songIndex int) error {
	pdfDir := filepath.Join(outputDir, "pdf")
	// HTML filename corresponds to ABC filename, so we use the same basename
	baseFilenameWithoutExt := strings.TrimSuffix(htmlFilename, ".html")

	// Search for HTML-generated PDFs with '_noten.pdf' suffix
	pattern := filepath.Join(pdfDir, baseFilenameWithoutExt+"_noten.pdf")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to glob HTML PDF files: %w", err)
	}

	slog.Info("distributing HTML PDF files", "pattern", pattern, "found", len(files))

	for _, pdfFile := range files {
		filename := filepath.Base(pdfFile)
		newFilename := fmt.Sprintf("%02d_%s", songIndex, filename)

		// HTML PDFs (including TOC) always go to "noten" directory
		// All HTML PDFs go to "noten" directory
		targetDir := filepath.Join(outputDir, "druckdateien", "noten")

		err := os.MkdirAll(targetDir, 0755)
		if err != nil {
			return fmt.Errorf("failed to create HTML target directory: %w", err)
		}

		targetFile := filepath.Join(targetDir, newFilename)
		err = s.copyFile(pdfFile, targetFile)
		if err != nil {
			return fmt.Errorf("failed to copy HTML PDF: %w", err)
		}

		slog.Info("distributed HTML PDF", "source", pdfFile, "target", targetFile)
	}

	return nil
}

func (s *projectService) getFolderPatterns(project *ent.Project) map[string]string {
	folderPatterns := map[string]string{
		"*_-A*_a3.pdf":          "klein",
		"*_-M*_a3.pdf":          "klein",
		"*_-O*_a3.pdf":          "klein",
		"*_-B*_a3.pdf":          "gross",
		"*_-X*_a3.pdf":          "gross",
		"*_noten.pdf":           "noten",
		"*_alle_Stimmen_a3.pdf": "alle_Stimmen",
		"*_alle Stimmen_a4.pdf": "alle_Stimmen_a4",
		"*_alle Stimmen_a3.pdf": "alle_Stimmen",
	}

	// Override default folder patterns with project-specific ones
	if configPatterns, ok := project.Config["folderPatterns"].(map[string]interface{}); ok {
		folderPatterns = make(map[string]string)
		for pattern, folder := range configPatterns {
			if folderStr, ok := folder.(string); ok {
				folderPatterns[pattern] = folderStr
			}
		}
	}

	return folderPatterns
}

// Render each song separately. F: can differ from the input filename and
// concurrent songs may share a prefix, so a glob in the shared PDF folder
// cannot reliably identify the outputs of this invocation.
func (s *projectService) renderABC(ctx context.Context, project *ent.Project, req BuildProjectRequest, name string, songIndex int, config []byte, owner string) error {
	outputDir := req.OutputDir
	stage, err := os.MkdirTemp(outputDir, ".render-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	args := []string{filepath.Join(outputDir, "abc", name), stage}
	if config != nil {
		path := filepath.Join(stage, "project.json")
		if err := os.WriteFile(path, config, 0600); err != nil {
			return err
		}
		args = append(args, path)
	}
	// The TS CLI otherwise emits both A3 and segmented A4 copies.
	args = append(args, "--format", req.Format)
	stdout, stderr, err := zupfnoter.Run(ctx, args...)
	if err != nil {
		return renderError(name, stdout, stderr, err)
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	var files []string
	for _, entry := range entries {
		file := entry.Name()
		switch {
		case strings.HasSuffix(file, ".pdf"), strings.HasSuffix(file, ".svg"):
			path := filepath.Join(outputDir, "pdf", file)
			// Publish without overwriting outputs from a different song.
			if err := copyFileWithFlags(filepath.Join(stage, file), path, os.O_EXCL); err != nil {
				return fmt.Errorf("publish %s for %s: %w", file, name, err)
			}
			if strings.HasSuffix(file, ".pdf") {
				files = append(files, path)
			}
		case file == name+".err.log":
			if err := os.Rename(filepath.Join(stage, file), filepath.Join(outputDir, "log", file)); err != nil {
				return err
			}
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("Zupfnoter produced no PDF for %s", name)
	}
	folderPatterns := s.getFolderPatterns(project)
	patterns := make([]string, 0, len(folderPatterns))
	for pattern := range folderPatterns {
		patterns = append(patterns, pattern)
	}
	// Try more specific rules before the *.pdf fallback.
	sort.Strings(patterns)
	sort.SliceStable(patterns, func(i, j int) bool { return len(patterns[i]) > len(patterns[j]) })

	for _, pdfFile := range files {
		filename := filepath.Base(pdfFile)
		if err := s.copyReference(outputDir, owner, pdfFile); err != nil {
			return err
		}
		newFilename := fmt.Sprintf("%02d_%s", songIndex, filename)
		var targetDir string

		for _, pattern := range patterns {
			folder := folderPatterns[pattern]
			matched, err := filepath.Match(pattern, filename)
			if err != nil {
				return fmt.Errorf("failed to match pattern: %w", err)
			}
			if matched {
				targetDir = filepath.Join(outputDir, "druckdateien", folder)
				break
			}
		}

		if targetDir == "" {
			slog.Error("no target folder found", "filename", filename)
			continue
		}

		err := os.MkdirAll(targetDir, 0755)
		if err != nil {
			return fmt.Errorf("failed to create target directory: %w", err)
		}

		targetFile := filepath.Join(targetDir, newFilename)
		err = s.copyFile(pdfFile, targetFile)
		if err != nil {
			return fmt.Errorf("failed to copy file: %w", err)
		}
	}

	return nil
}

func (s *projectService) copyFile(src, dst string) error {
	return copyFileWithFlags(src, dst, os.O_TRUNC)
}

func copyFileWithFlags(src, dst string, flags int) error {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return err
	}

	if !sourceFileStat.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", src)
	}

	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|flags, 0666)
	if err != nil {
		return err
	}
	_, err = io.Copy(destination, source)
	closeErr := destination.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// sanitizePDF cleans and optimizes a PDF file
func sanitizePDF(inputPath, outputPath string) error {
	// Log the start of sanitization
	slog.Debug("starting PDF sanitization",
		"input", inputPath,
		"output", outputPath,
		"size_before", getFileSize(inputPath))

	// Create a new configuration with relaxed validation
	conf := pdfcpuModel.NewDefaultConfiguration()
	conf.ValidationMode = pdfcpuModel.ValidationRelaxed // More permissive validation
	conf.WriteObjectStream = true                       // Enable object streams for smaller files
	conf.WriteXRefStream = true                         // Enable cross-reference streams
	conf.Eol = "\n"                                     // Use standard newline

	// Log the configuration
	slog.Debug("PDF optimization configuration",
		"validation_mode", conf.ValidationMode,
		"write_object_stream", conf.WriteObjectStream,
		"write_xref_stream", conf.WriteXRefStream)

	// Perform the optimization
	startTime := time.Now()
	err := api.OptimizeFile(inputPath, outputPath, conf)
	duration := time.Since(startTime)

	// Log the result
	if err != nil {
		slog.Error("PDF sanitization failed",
			"input", inputPath,
			"error", err,
			"duration", duration)
	} else {
		slog.Debug("PDF sanitization successful",
			"input", inputPath,
			"output", outputPath,
			"size_before", getFileSize(inputPath),
			"size_after", getFileSize(outputPath),
			"duration", duration)
	}

	return err
}

// getFileSize returns the size of a file in a human-readable format
func getFileSize(path string) string {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return "unknown"
	}
	return fmt.Sprintf("%.2f KB", float64(fileInfo.Size())/1024)
}

func (s *projectService) mergePDFs(dir, dest string) error {
	slog.Info("merging pdf files", "dir", dir, "dest", dest)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		slog.Warn("directory does not exist, skipping merge", "dir", dir)
		return nil
	}

	// Special logging for the problematic TOC file
	if strings.Contains(dest, "noten") {
		tocPath := filepath.Join(dir, "00_00_inhaltsverzeichnis_noten.pdf")
		if _, err := os.Stat(tocPath); err == nil {
			// File exists, log its size and other details
			fileInfo, _ := os.Stat(tocPath)
			slog.Info("TOC file details before merge",
				"path", tocPath,
				"size", fileInfo.Size(),
				"modTime", fileInfo.ModTime())
		}
	}

	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.ToLower(filepath.Ext(path)) == ".pdf" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk directory: %w", err)
	}

	if len(files) == 0 {
		slog.Warn("no PDF files found to merge", "dir", dir)
		return nil
	}

	// Create temporary directory for sanitized PDFs
	tempDir, err := os.MkdirTemp("", "pdfclean")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Sanitize each PDF before merging
	sanitizedFiles := make([]string, 0, len(files))
	for i, file := range files {
		sanitizedFile := filepath.Join(tempDir, fmt.Sprintf("sanitized_%d.pdf", i))
		if err := sanitizePDF(file, sanitizedFile); err != nil {
			slog.Warn("failed to sanitize PDF, using original", "file", file, "error", err)
			sanitizedFiles = append(sanitizedFiles, file) // Fallback to original on error
		} else {
			sanitizedFiles = append(sanitizedFiles, sanitizedFile)
		}
	}

	slog.Info("merging PDF files", "count", len(sanitizedFiles), "from", dir, "to", dest, "files", sanitizedFiles)
	err = api.MergeCreateFile(sanitizedFiles, dest, false, nil)
	if err != nil {
		return fmt.Errorf("failed to merge pdf files: %w", err)
	}

	slog.Info("successfully merged PDF files", "dest", dest)
	return nil
}

// Use actual rendered filenames, including any F: override, for references.
func (s *projectService) copyReference(outputDir, owner, pdf string) error {
	if owner == "" {
		return nil
	}
	if !filepath.IsLocal(owner) {
		return fmt.Errorf("invalid copyright directory %q", owner)
	}
	dir := filepath.Join(outputDir, "referenz", owner)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return s.copyFile(pdf, filepath.Join(dir, filepath.Base(pdf)))
}

// Supply missing ABC reference and output name only in the build copy.
func renderableABC(data []byte, name string) []byte {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	hasX, hasF := false, false
	for _, line := range bytes.Split(data, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("K:")) {
			break
		}
		hasX = hasX || bytes.HasPrefix(line, []byte("X:"))
		hasF = hasF || bytes.HasPrefix(line, []byte("F:"))
	}
	if !hasX {
		data = append([]byte("X:1\n"), data...)
	}
	if !hasF {
		i := bytes.Index(data, []byte("\nK:"))
		if i >= 0 {
			f := "F:" + strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + "\n"
			data = append(data[:i+1:i+1], append([]byte(f), data[i+1:]...)...)
		}
	}
	return data
}

func renderTocABC(template string, songs []*ent.ProjectSong) (string, error) {
	var lines, words []string
	for i, song := range songs {
		entry := fmt.Sprintf("%02d %s", i+1, song.Edges.Song.Title)
		if info := song.Edges.Song.Tocinfo; info != "" {
			entry += " - " + info
		}
		lines = append(lines, entry)
		words = append(words, "W:"+entry)
	}
	template = strings.NewReplacer("W:{{TOC}}", "W:#{TOC_ENTRIES}", "W:#{TOC}", "W:#{TOC_ENTRIES}").Replace(template)
	body := strings.ReplaceAll(template, "W:#{TOC_ENTRIES}", strings.Join(words, "\n")+"\n")
	if strings.TrimSpace(strings.ReplaceAll(template, "\r\n", "\n")) != strings.TrimSpace(defaultTocTemplate) {
		return body, nil
	}
	// The stock template has no music. Zupfnoter needs a measure to parse
	// the tune and an explicit text block to print its W: entries.
	text, err := json.Marshal(strings.Join(lines, "\n"))
	if err != nil {
		return "", err
	}
	body = strings.Replace(strings.ReplaceAll(body, "\r\n", "\n"), "K:C\n", "F:00_inhaltsverzeichnis\nK:C\nx4 |]\n", 1)
	return body + "\n" + zupfnoterConfigString + "\n" + `{"extract":{"0":{"notes":{"toc":{"text":` + string(text) + `,"pos":[40,60],"style":"normal"}}}}}` + "\n", nil
}

func renderError(name, stdout, stderr string, cause error) error {
	// Node prints the whole minified source line before the actual exception.
	detail := ""
	for _, stream := range []string{stderr, stdout} {
		for _, line := range strings.Split(stream, "\n") {
			if len(line) > 512 {
				continue
			}
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "at ") || strings.HasPrefix(line, "Node.js") {
				continue
			}
			detail = line
			if strings.Contains(line, "Error") {
				break
			}
		}
		if detail != "" {
			break
		}
	}
	if detail == "" {
		return fmt.Errorf("Zupfnoter failed for %s: %w", name, cause)
	}
	return fmt.Errorf("Zupfnoter failed for %s: %s (%w)", name, detail, cause)
}
