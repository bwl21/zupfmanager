package core

import (
	"context"
	"errors"
	"os"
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
	if _, err := (&projectService{}).extractConfigFromABCFile([]byte(got)); err != nil {
		t.Fatal(err)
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
