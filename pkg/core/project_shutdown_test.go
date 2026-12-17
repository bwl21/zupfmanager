package core

import (
	"context"
	"testing"
)

func TestShutdownProtectsActiveBuilds(t *testing.T) {
	services, cleanup := setupProjectTest(t)
	defer cleanup()
	project := services.Project.(*projectService)
	ctx := context.Background()
	p, err := project.Create(ctx, CreateProjectRequest{Title: "Probe", ShortName: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"pending", "running"} {
		project.buildResults["active"] = &BuildResult{ProjectID: p.ID, Status: state}
		if err := project.ClearBuildHistory(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if project.PrepareShutdown() {
			t.Fatalf("allowed shutdown during %s build", state)
		}
	}
	project.buildResults["active"].Status = "completed"
	if !project.PrepareShutdown() {
		t.Fatal("completed build blocked shutdown")
	}
	if _, err := project.BuildProject(ctx, BuildProjectRequest{ProjectID: p.ID}); err == nil {
		t.Fatal("build admitted during shutdown")
	}
}
