package core

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bwl21/zupfmanager/internal/ent"
)

func TestEmptySelectionPreservesBuild(t *testing.T) {
	services, cleanup := setupProjectTest(t)
	defer cleanup()
	ctx := context.Background()
	project, err := services.Project.Create(ctx, CreateProjectRequest{Title: "Test", ShortName: "empty"})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll("empty/pdf", 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("empty/pdf/previous.pdf", []byte("previous"), 0644); err != nil {
		t.Fatal(err)
	}
	err = services.Project.ExecuteProjectBuild(ctx, BuildProjectRequest{ProjectID: project.ID, PriorityThreshold: 1, OutputDir: "empty"})
	if err == nil || !strings.Contains(err.Error(), "no songs selected") {
		t.Fatalf("unexpected result: %v", err)
	}
	if _, err = os.Stat("empty/pdf/previous.pdf"); err != nil {
		t.Fatal(err)
	}
}

func TestRenderableABC(t *testing.T) {
	raw := "T:Amazing Grace\nK:G\nG2 B |\n"
	got := renderableABC([]byte(raw), "amazing_grace.abc")
	want := "X:1\nT:Amazing Grace\nF:amazing_grace\nK:G\nG2 B |\n"
	if string(got) != want || string(renderableABC(got, "other.abc")) != want {
		t.Fatalf("bad headers: %s", got)
	}
}

func TestRenderTocABC(t *testing.T) {
	song := &ent.ProjectSong{}
	song.Edges.Song = &ent.Song{Title: `A "song"`, Tocinfo: "extra"}
	songs := []*ent.ProjectSong{song}
	got, err := renderTocABC(defaultTocTemplate, songs)
	if err != nil || !strings.Contains(got, "x4 |]") || !strings.Contains(got, `"text":"01 A \"song\" - extra"`) {
		t.Fatalf("%v: %s", err, got)
	}
	if _, cfg, ok := strings.Cut(got, zupfnoterConfigString); !ok || !json.Valid([]byte(cfg)) {
		t.Fatal("missing or invalid TOC config")
	}
	custom, err := renderTocABC("X:9\nK:G\nG |\nW:{{TOC}}", songs)
	if err != nil || custom != "X:9\nK:G\nG |\nW:01 A \"song\" - extra\n" {
		t.Fatalf("%v: %q", err, custom)
	}
}

func TestRenderErrorSkipsMinifiedSource(t *testing.T) {
	stderr := "bundle.js:1\n" + strings.Repeat("x", 1600000) + "\nError [ParserError]: invalid JSON\n at parse()"
	err := renderError("toc.abc", "processing", stderr, errors.New("exit status 1"))
	if len(err.Error()) > 150 || !strings.Contains(err.Error(), "ParserError") {
		t.Fatal("missing or oversized diagnostic")
	}
}

func TestBundledTypeScriptRenderer(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("requires Node.js")
	}
	t.Setenv("ZUPFNOTER_PATH", "")
	dir := t.TempDir()
	for _, sub := range []string{"abc", "pdf"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0755); err != nil {
			t.Fatal(err)
		}
	}
	input := filepath.Join(dir, "source.abc")
	const abc = `X:1
T:Test
F:other
K:C
C D E F|]

%%%%zupfnoter.config
{"produce":[0],"extract":{"0":{"filenamepart":"original"}}}

%%%%zupfnoter.resources
{}
`
	if err := os.WriteFile(input, []byte(abc), 0644); err != nil {
		t.Fatal(err)
	}
	project := &ent.Project{ShortName: "TS", Title: "Demo", Config: map[string]any{
		"extract":        map[string]any{"0": map[string]any{"filenamepart": "#{PREFIX}-#{PROJECT_SHORT_NAME}-#{PROJECT_TITLE}-#{the_index}"}},
		"folderPatterns": map[string]any{"*.pdf": "rest", "*_a3.pdf": "large"},
	}}
	song := &ent.ProjectSong{}
	song.Edges.Song = &ent.Song{Filename: "source.abc", Title: "Test", Copyright: "Test"}
	s := &projectService{}
	req := BuildProjectRequest{AbcFileDir: dir, OutputDir: dir, Format: DefaultBuildFormat}
	if err := s.buildSong(context.Background(), req, 1, song, project); err != nil {
		t.Fatal(err)
	}
	if err := s.createToc(context.Background(), project, []*ent.ProjectSong{song}, req); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"pdf/other_TS-TS-Demo-01_a3.svg", "druckdateien/large/01_other_TS-TS-Demo-01_a3.pdf", "referenz/Test/other_TS-TS-Demo-01_a3.pdf", "pdf/00_inhaltsverzeichnis_alle Stimmen_a3.pdf"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || len(data) == 0 || strings.HasSuffix(file, ".pdf") && !strings.HasPrefix(string(data), "%PDF-") {
			t.Errorf("invalid %s: %v", file, err)
		}
	}
	if files, err := filepath.Glob(filepath.Join(dir, "pdf", "*_a4.*")); err != nil || len(files) != 0 {
		t.Fatalf("unexpected A4 output: %v (%v)", files, err)
	}
	if data, err := os.ReadFile(input); err != nil || string(data) != abc {
		t.Fatal("original changed")
	}
	if err := s.renderABC(context.Background(), project, req, "source.abc", 1, []byte("{"), ""); err == nil || !strings.Contains(err.Error(), "source.abc") {
		t.Fatalf("expected CLI error, got %v", err)
	}
}

func TestBuildFormatSelection(t *testing.T) {
	for _, format := range []string{"", "A3", "A4", "A3-A4"} {
		if err := ValidateBuildProjectRequest(BuildProjectRequest{ProjectID: 1, Format: format}); err != nil {
			t.Errorf("%q: %v", format, err)
		}
	}
	if err := ValidateBuildProjectRequest(BuildProjectRequest{ProjectID: 1, Format: "A2"}); err == nil {
		t.Fatal("invalid format accepted")
	}
	if DefaultBuildFormat != "A3" {
		t.Fatal("expected A3 by default")
	}
}
