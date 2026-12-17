package cmd

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/bwl21/zupfmanager/pkg/api"
	"github.com/bwl21/zupfmanager/pkg/core"
	"github.com/spf13/cobra"
)

// apiCmd represents the api command
var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Start the REST API server",
	Long: `Start the REST API server to provide HTTP endpoints for Zupfmanager functionality.

The API server provides endpoints for:
- Importing ABC notation files
- Managing projects and songs
- Searching and listing content

The server listens on 127.0.0.1 and includes an embedded frontend by default. Use --frontend to override with external files.

Options:
- Embedded frontend: zupfmanager api --port 8080
- External frontend: zupfmanager api --port 8080 --frontend frontend/dist

Access the web interface at http://localhost:8080/
Access the API documentation at http://localhost:8080/swagger/index.html`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		port, _ := cmd.Flags().GetInt("port")
		frontendPath, _ := cmd.Flags().GetString("frontend")

		listener, err := api.ListenLocal(port)
		if err != nil {
			return err
		}
		return runAPI(listener, frontendPath, nil)
	},
}

func runAPI(listener net.Listener, frontendPath string, openBrowser func(string) error) error {
	defer listener.Close()
	// Auto-detect frontend path if not provided
	if frontendPath == "" {
		// Check for frontend files in common locations
		possiblePaths := []string{
			"dist/frontend",
			"frontend/dist",
			"frontend", // Development: direct source folder
		}
		for _, path := range possiblePaths {
			if _, err := os.Stat(filepath.Join(path, "index.html")); err == nil {
				frontendPath = path
				slog.Info("Auto-detected frontend path", "path", frontendPath)
				break
			}
		}
	}

	// Try to get embedded config filesystem
	var embeddedConfigFS fs.FS
	if configFS, err := api.GetDefaultConfigFS(); err == nil {
		embeddedConfigFS = configFS
	}

	// Create services with embedded config support
	services, err := core.NewServicesWithEmbedded(context.Background(), embeddedConfigFS)
	if err != nil {
		return err
	}
	defer services.Close()

	// Create API server with embedded frontend (fallback to external if provided)
	server := api.NewServer(services, api.ServerOptions{
		FrontendPath: frontendPath, // Used as fallback if embedded fails
		UseEmbedded:  true,         // Try embedded frontend first
		Version:      Version,
		GitCommit:    GitCommit,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if wd, err := os.Getwd(); err == nil {
		slog.Info("Current working directory", "path", wd)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	if openBrowser != nil {
		url := "http://" + listener.Addr().String() + "/"
		if err := openBrowser(url); err != nil {
			slog.Warn("Open this URL in your browser", "url", url, "error", err)
		}
	}
	select {
	case err := <-done:
		return err
	case <-server.ShutdownRequested():
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Stop(shutdownCtx); err != nil {
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func init() {
	rootCmd.AddCommand(apiCmd)
	apiCmd.Flags().IntP("port", "p", 8080, "Port to run the API server on")
	apiCmd.Flags().StringP("frontend", "f", "", "Path to frontend dist directory (optional)")
}
