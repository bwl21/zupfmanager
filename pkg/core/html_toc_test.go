package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bwl21/zupfmanager/internal/ent"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func TestCreateHTMLToc(t *testing.T) {
	// Create test project
	project := &ent.Project{
		ShortName: "TEST",
		Title:     "Notensammlung",
		Config:    make(map[string]interface{}),
	}

	// Create test songs
	projectSongs := []*ent.ProjectSong{
		{
			Edges: ent.ProjectSongEdges{
				Song: &ent.Song{
					Title:    "Test Song 1",
					Filename: "test1.abc",
					Tocinfo:  "Komponist A",
				},
			},
		},
		{
			Edges: ent.ProjectSongEdges{
				Song: &ent.Song{
					Title:    "Test Song 2",
					Filename: "test2.abc",
					Tocinfo:  "Komponist B",
				},
			},
		},
		{
			Edges: ent.ProjectSongEdges{
				Song: &ent.Song{
					Title:    "Test Song 3",
					Filename: "test3.abc",
					// No Tocinfo to test empty case
				},
			},
		},
	}

	// Create temporary output directory
	outputDir, err := os.MkdirTemp("", "html_toc_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(outputDir)

	// Create service
	service := &projectService{}

	// Test HTML TOC creation
	err = service.createHTMLToc(context.Background(), project, projectSongs, outputDir)
	if err != nil {
		t.Fatalf("Failed to create HTML TOC: %v", err)
	}

	// Check if HTML file was created
	htmlFile := filepath.Join(outputDir, "html", "00_inhaltsverzeichnis.html")
	if _, err := os.Stat(htmlFile); os.IsNotExist(err) {
		t.Fatalf("HTML TOC file was not created: %s", htmlFile)
	}

	// Read and validate HTML content
	content, err := os.ReadFile(htmlFile)
	if err != nil {
		t.Fatalf("Failed to read HTML file: %v", err)
	}

	htmlContent := string(content)

	// Validate HTML structure
	if !strings.Contains(htmlContent, "<!DOCTYPE html>") {
		t.Error("HTML should contain DOCTYPE declaration")
	}

	for _, expected := range []string{
		`<title>Inhaltsverzeichnis - Notensammlung</title>`,
		`<h1>Notensammlung</h1>`,
		`<h2>TEST</h2>`,
		`<div class="toc-entries">`,
	} {
		if strings.Count(htmlContent, expected) != 1 {
			t.Errorf("expected exactly one %q", expected)
		}
	}

	// Check numbering, order and the optional composer in the paragraph layout.
	entries := strings.Split(htmlContent, `<p class="toc-entry">`)[1:]
	if len(entries) != len(projectSongs) {
		t.Fatalf("got %d entries, want %d", len(entries), len(projectSongs))
	}
	for i, want := range []string{
		`<span class="toc-number">01</span> <span class="toc-title">Test Song 1 - Komponist A</span>`,
		`<span class="toc-number">02</span> <span class="toc-title">Test Song 2 - Komponist B</span>`,
		`<span class="toc-number">03</span> <span class="toc-title">Test Song 3</span>`,
	} {
		entry, _, closed := strings.Cut(entries[i], "</p>")
		if got := strings.Join(strings.Fields(entry), " "); !closed || got != want {
			t.Errorf("entry %d: got %q, want %q followed by </p>", i+1, got, want)
		}
	}

	// Validate print styles
	if !strings.Contains(htmlContent, "@media print") {
		t.Error("HTML should contain print-specific CSS")
	}

	if !strings.Contains(htmlContent, "@page") {
		t.Error("HTML should contain page formatting CSS")
	}

	if !testing.Short() {
		pdf := filepath.Join(outputDir, "druckdateien", "noten", "00_00_inhaltsverzeichnis_noten.pdf")
		t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // Keep pdfcpu configuration local to the test.
		pages, err := api.PageCountFile(pdf)
		if err != nil {
			t.Fatalf("read printable TOC PDF: %v", err)
		}
		if pages != 1 {
			t.Errorf("TOC PDF has %d pages, want 1", pages)
		}
	}
}
