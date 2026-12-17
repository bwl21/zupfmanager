package cmd

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"github.com/bwl21/zupfmanager/pkg/api"
	"github.com/spf13/cobra"
)

func init() {
	var terminal, noBrowser bool
	cmd := &cobra.Command{
		Use:          "finder [directory]",
		Aliases:      []string{"ui"},
		Short:        "Open this folder in Zupfmanager, reusing an existing server on this Mac",
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				if err := os.Chdir(args[0]); err != nil {
					return err
				}
			}
			listener, url, err := finderInstance(terminal)
			if err != nil {
				return err
			}
			if url != "" {
				fmt.Println(url)
				if noBrowser {
					return nil
				}
				return openURL(url)
			}
			if terminal {
				return startTerminal()
			}
			if noBrowser {
				return runAPI(listener, "", nil)
			}
			return runAPI(listener, "", openURL)
		},
	}
	cmd.Flags().BoolVar(&terminal, "terminal", false, "Start a new server in Terminal for a Finder Quick Action")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "Print the address without opening the browser")
	cmd.MarkFlagsMutuallyExclusive("terminal", "no-browser")
	rootCmd.AddCommand(cmd)
}

func openURL(url string) error {
	return exec.Command("/usr/bin/open", url).Run()
}

func startTerminal() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.IndexFunc(dir+binary, unicode.IsControl) >= 0 {
		return errors.New("cannot send control characters to Terminal")
	}
	// Pass paths as arguments, never interpolate Finder input into AppleScript.
	const script = `on run argv
		set launchCommand to "cd -- " & quoted form of (item 1 of argv) & " && " & quoted form of (item 2 of argv) & " finder"
		tell application "Terminal"
			activate
			do script launchCommand
		end tell
	end run`
	command := exec.Command("/usr/bin/osascript", "-e", script, "--", dir, binary)
	command.Stderr = os.Stderr
	return command.Run()
}

// Serialize discovery and bind across concurrent Finder invocations. The
// terminal child repeats discovery before opening the database.
func finderInstance(terminal bool) (net.Listener, string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, "", err
	}
	dir := filepath.Join(cache, "Zupfmanager")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, "", err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "finder.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, "", err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, "", err
	}
	url, err := existingServer()
	if err != nil || url != "" || terminal {
		return nil, url, err
	}
	listener, err := nextLocalPort(18765)
	return listener, "", err
}

func nextLocalPort(first int) (net.Listener, error) {
	for port := first; port <= 65535; port++ {
		listener, err := api.ListenLocal(port)
		if !errors.Is(err, syscall.EADDRINUSE) {
			return listener, err
		}
	}
	return nil, errors.New("no available local port")
}

// Match the folder by filesystem identity, including through symlinks.
// Only inspect this user's Zupfmanager processes, never probe unrelated ports.
func existingServer() (string, error) {
	out, err := exec.Command("/usr/sbin/lsof", "-w", "-nP", "+c", "0", "-a",
		"-u", strconv.Itoa(os.Getuid()), "-c", "zupfmanager", "-d", "cwd", "-Fpc", "--", ".").Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 && len(exit.Stderr) == 0 {
			return "", nil
		}
		return "", fmt.Errorf("check running servers: %w", err)
	}
	var pid string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "p") {
			pid = line[1:]
		}
		if line != "czupfmanager" || pid == "" || pid == strconv.Itoa(os.Getpid()) {
			continue
		}
		listeners, err := exec.Command("/usr/sbin/lsof", "-w", "-nP", "-a", "-p", pid,
			"-iTCP", "-sTCP:LISTEN", "-Fn").Output()
		if err != nil {
			continue // The other invocation may be starting or stopping.
		}
		for _, field := range strings.Fields(string(listeners)) {
			host, port, err := net.SplitHostPort(strings.TrimPrefix(field, "n"))
			if err == nil && (host == "127.0.0.1" || host == "*") {
				return "http://127.0.0.1:" + port + "/", nil
			}
		}
	}
	return "", nil
}
