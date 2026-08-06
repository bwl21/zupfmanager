package zupfnoter

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"

	_ "embed"
)

var (
	//go:embed zupfnoter-cli.min.js
	zupfnoter []byte

	ZupfnoterPath string
)

func init() {
	ZupfnoterPath = os.Getenv("ZUPFNOTER_PATH")
}

func Run(ctx context.Context, args ...string) (string, string, error) {
	var stdoutBuf, stderrBuf bytes.Buffer

	if os.Getenv("ZUPFNOTER_DEBUG") != "" {
		var files []string
		for _, arg := range args {
			fc, _ := os.ReadFile(arg)
			files = append(files, string(fc))
		}
		slog.Info("running zupfnoter", "args", args, "files", files)
		return "", "", nil
	}

	scriptPath := ZupfnoterPath
	if scriptPath == "" {
		// Do not keep the embedded script in the system temp directory between
		// invocations. macOS may remove old files from /var/folders, leaving the
		// package-level path pointing at a file that no longer exists.
		tempFile, err := os.CreateTemp("", "zupfnoter-*.js")
		if err != nil {
			return "", "", fmt.Errorf("failed to create zupfnoter script: %w", err)
		}
		scriptPath = tempFile.Name()
		defer os.Remove(scriptPath)
		if _, err := tempFile.Write(zupfnoter); err != nil {
			tempFile.Close()
			return "", "", fmt.Errorf("failed to write zupfnoter script: %w", err)
		}
		if err := tempFile.Close(); err != nil {
			return "", "", fmt.Errorf("failed to close zupfnoter script: %w", err)
		}
	}

	cmd := exec.CommandContext(ctx, "node", append([]string{scriptPath}, args...)...)
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Run()
	return stdoutBuf.String(), stderrBuf.String(), err
}
