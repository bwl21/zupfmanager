package zupfnoter

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

//go:embed zupfnoter-cli.min.mjs
var cli []byte

// Run uses the bundled TypeScript renderer unless a developer supplies a CLI.
func Run(ctx context.Context, args ...string) (string, string, error) {
	node, err := exec.LookPath("node")
	if err != nil {
		return "", "", fmt.Errorf("Zupfnoter TS requires Node.js on PATH: %w", err)
	}
	var cmd *exec.Cmd
	if path := os.Getenv("ZUPFNOTER_PATH"); path != "" {
		cmd = exec.CommandContext(ctx, node, append([]string{path}, args...)...)
	} else {
		// Avoid temporary scripts and module lookup in the installation directory.
		cmd = exec.CommandContext(ctx, node, append([]string{"--input-type=module", "-"}, args...)...)
		cmd.Stdin = bytes.NewReader(cli)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if os.Getenv("ZUPFNOTER_DEBUG") != "" {
		slog.Info("Zupfnoter", "args", cmd.Args, "stdout", stdout.String(), "exit", err)
	}
	return stdout.String(), stderr.String(), err
}
