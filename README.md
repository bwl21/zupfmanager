# Zupfmanager

Zupfmanager is a specialized tool for managing and building music projects for zither (zupf) instruments. It helps organize ABC notation music files, manage project configurations, and generate sheet music using the Zupfnoter renderer.

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Features

- **Project Management**: Manage music projects with customizable configurations
- **Song Organization**: Organize songs in projects with priority and difficulty settings
- **ABC Import**: Import ABC notation files into the song database with automatic path persistence
- **Sheet Music Generation**: Build projects to generate sheet music in PDF format
- **Web Interface**: Modern Vue.js frontend with improved modal dialogs for configuration editing
- **Command-line Interface (CLI)**: Full automation and scripting support
- **Finder integration** opens a workspace on macOS and reuses an existing local server for that folder.

### Recent Improvements

- **Import Path Persistence**: The application now remembers your last import directory and automatically pre-fills it on subsequent visits. Quick Import feature intelligently shows re-import option for your most recent directory.
- **Enhanced Project Configuration Modal**: Improved layout with 80% viewport coverage, centered positioning, and expandable textarea for better JSON editing experience
- **Consistent Button Spacing**: Implemented uniform button spacing across all components using `gap-4` and explicit margins to ensure buttons never touch each other
- **Fixed Project Configuration Management**: Restored full functionality for loading, editing, and saving project configurations with proper default config loading and JSON persistence

## Installation


### Prerequisites

- Go 1.23 or higher
- Node.js 22 or newer on PATH (tested with Node.js 24)

### From Source

```bash
# Clone the repository
git clone https://github.com/bwl21/zupfmanager.git
cd zupfmanager

# Build the application
make build
```

### Binary Releases

Download the latest binary for your platform from the [Releases](https://github.com/bwl21/zupfmanager/releases) page.

## Usage

### Command Line Interface

Zupfmanager provides a comprehensive CLI for managing projects and songs:

```bash
# Show help
zupfmanager --help

# Start API server only
zupfmanager api --port 8080

# Start integrated server (API + Frontend)
zupfmanager api --port 8080 --frontend frontend/dist

# Or use the embedded frontend (after 'make build')
./dist/zupfmanager api --port 8080

# Project Management
zupfmanager project list                                # List all projects
zupfmanager project create "My Project" "MP"            # Create a new project
zupfmanager project show <project-id>                   # Show project details
zupfmanager project edit-config <project-id>            # Edit project configuration
zupfmanager project add-song <project-id> <song-id>     # Add a song to a project
zupfmanager project remove-song <project-id> <song-id>  # Remove a song from a project
zupfmanager project edit-song <project-id> <song-id>    # Edit song settings in a project
zupfmanager project build <project-id>                  # Build a project

# Song Management
zupfmanager song list                                   # List all songs
zupfmanager song show <song-id>                         # Show song details
zupfmanager song search <query>                         # Search for songs by title and filename
zupfmanager song search <query> --title                 # Search only in song titles
zupfmanager song search <query> --filename              # Search only in filenames
zupfmanager song search <query> --genre                 # Search only in genres
zupfmanager song delete <song-id>                       # Delete a song (with confirmation)
zupfmanager song delete <song-id> --force               # Delete a song without confirmation

# Import ABC Files
zupfmanager import <directory>                          # Import ABC files from a directory
                                                        # The last import path is automatically saved

# Open the web interface on macOS
zupfmanager finder                                      # Also available as zupfmanager ui
```

### Web Interface

The web interface provides a modern, user-friendly way to manage your music projects:

**Import Features:**
- **Smart Path Persistence**: Automatically remembers your last import directory
- **Quick Re-import**: One-click re-import from your most recent directory
- **Drag & Drop Support**: Easy file and directory selection
- **Real-time Progress**: Live feedback during import operations

**Project Management:**
- **Visual Project Overview**: See all projects and their songs at a glance
- **Inline Configuration Editing**: Edit project configurations with syntax highlighting
- **Build Status Tracking**: Monitor build progress and view results
- **Song Assignment**: Easily add/remove songs from projects with priority and difficulty settings

**Song Management:**
- **Full CRUD Operations**: Create (import), read, update, and delete songs
- **Advanced Search**: Search by title, filename, or genre with flexible filtering options
- **Smart Delete Protection**: Prevents deletion of songs used in projects
- **Dependency Checking**: Shows which projects use a song before deletion
- **Confirmation Dialogs**: Safe deletion with user confirmation

Access the web interface by starting the API server and opening http://localhost:8080 in your browser.

### Finder and the built-in handbook (macOS)

Install the executable and the Quick Action from a checkout after running
`make build`. The workflow expects the executable at `~/go/bin/zupfmanager`.

```bash
mkdir -p "$HOME/go/bin" "$HOME/Library/Services"
install -m 755 dist/zupfmanager "$HOME/go/bin/zupfmanager"
ditto "macos/Zupfmanager starten.workflow" "$HOME/Library/Services/Zupfmanager starten.workflow"
```

Right-click a **folder** in Finder and choose **Quick Actions → Zupfmanager starten**.
Allow macOS to control Terminal if prompted. The folder becomes the working
directory and contains the SQLite database `zupfmanager.db`. The command
`zupfmanager finder [directory]` (alias `ui`) uses the first available
loopback port starting at 18765. Reopening the same folder opens its existing
server. Use `--no-browser` to skip launching a browser.

The **Handbuch** tab at `/handbuch` includes a German tutorial, printing
instructions and troubleshooting. Use **Server stoppen** to stop only the
server for the displayed folder. Pending and running builds block this action.
The regular `api` command still defaults to port 8080. Both commands bind to
127.0.0.1. Restart any servers from older releases to apply this change.

### Building Projects

To build a project and generate sheet music:

```bash
zupfmanager project build <project-id> --abc-file-dir <abc-files-directory> --output-dir <output-directory>
```

This will:
1. Process all songs in the project
2. Merge project configuration with song-specific configurations
3. Generate PDF sheet music using Zupfnoter
4. Save output files to the specified directory

## Data Model
# Data Model - This section describes the data model used by Zupfmanager.

Zupfmanager uses a simple data model with three main entities:

1. **Project**: A collection of songs with a title, short name, and configuration
2. **Song**: An ABC notation file with metadata
3. **ProjectSong**: A join entity that connects projects and songs with additional attributes like priority and difficulty

## Configuration
# Configuration - This section describes how to configure projects.

Projects can be configured with custom settings that override or extend the default configurations in ABC files. The configuration is stored in JSON format and can be edited using the `project edit-config` command.

## ABC File Format
# ABC File Format - This section describes the ABC file format used by Zupfmanager.

Zupfmanager works with ABC notation files that include Zupfnoter-specific configuration. A typical ABC file structure:

```
X:123
T:Song Title
...ABC notation...

%%%%zupfnoter.config
{
  "produce": [1, 2],
  "extract": {
    "0": {
      "title": "View",
      ...
    },
    "1": {
      "title": "Extract 1",
      ...
    }
  }
}
```

## Development
# Development - This section describes how to set up a development environment, build, run, and debug the application.

### Prerequisites

- Go 1.23 or higher
- Node.js 22 or newer on PATH (tested with Node.js 24)
- SQLite (for local development database)
- Make (for build automation)

### Project Structure

- **cmd/**: Command-line interface implementation using Cobra
- **internal/**: Internal packages
  - **database/**: Database connection and management
  - **ent/**: Entity definitions and database schema
  - **ui/**: Terminal user interface using Bubble Tea
  - **zupfnoter/**: Integration with Zupfnoter renderer
- **testdata/**: Sample ABC files for testing

### Setting Up Development Environment

1. **Clone the repository**:
   ```bash
   git clone https://github.com/bwl21/zupfmanager.git
   cd zupfmanager
   ```

2. **Install dependencies**:
   ```bash
   # Install Go dependencies
   go mod download

   ```

The Go executable embeds Zupfnoter TS 0.18.3 and its CLI dependencies.
Choose **Print format** in the build dialog. A3 is the default. A4 splits
each sheet across multiple pages. A3 + A4 generates both versions.
The selection applies to songs and the ABC table of contents. HTML printing
uses its own page layout. The CLI accepts `project build ID --format A3-A4`.
The build API accepts `format` with values `A3`, `A4` or `A3-A4`.
PDFs and SVGs are written to the project's `pdf/` folder. Only PDFs enter
the print folders. No separate CLI installation or path setting is required.

### Building the Application

```bash
# Build the embedded application for the current platform
make build
./dist/zupfmanager --help
./dist/zupfmanager api
```

### Testing

Comprehensive test suite using Go's built-in testing framework:

```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v -cover ./...

# Run specific package tests
go test -v ./pkg/core
go test -v ./pkg/api/handlers

# Run integration tests (requires build)
make build
go test -v -tags=integration ./...

# Run tests with race detection
go test -v -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

#### Test Categories

- **Unit Tests**: Individual component testing (`*_test.go` files)
  - `pkg/core/*_test.go`: Core business logic
  - `pkg/api/handlers/*_test.go`: API endpoint handlers
- **Integration Tests**: End-to-end workflow testing (`integration_test.go`)
  - Full application workflows
  - CLI command testing
  - Performance benchmarks
- **API Tests**: HTTP endpoint testing using `httptest`
  - REST API functionality
  - Error handling
  - Request/response validation

#### Test Structure

```
├── pkg/core/
│   ├── import_test.go      # Import service tests
│   ├── project_test.go     # Project service tests
│   ├── song_test.go        # Song service tests
│   └── services_test.go    # Service integration tests
├── pkg/api/handlers/
│   ├── import_test.go      # Import API tests
│   └── api_test.go         # Complete API test suite
└── integration_test.go     # Full integration tests
```

#### Test Requirements

- Go 1.23+
- Built application for integration tests: `make build`
- Temporary directory access for test databases

#### Writing Tests

Follow Go testing conventions:

```go
func TestServiceFunction(t *testing.T) {
    // Setup
    services, err := core.NewServices()
    require.NoError(t, err)
    defer services.Close()
    
    ctx := context.Background()
    
    // Test cases
    t.Run("success_case", func(t *testing.T) {
        result, err := services.SomeService.DoSomething(ctx)
        assert.NoError(t, err)
        assert.Equal(t, expected, result)
    })
    
    t.Run("error_case", func(t *testing.T) {
        _, err := services.SomeService.DoSomethingInvalid(ctx)
        assert.Error(t, err)
    })
}
```

#### Test Features

- **Automatic Database Setup**: Each test gets a fresh, isolated database
- **Resource Management**: Automatic cleanup with `defer services.Close()`
- **Concurrent Testing**: Tests can run in parallel safely
- **Coverage Analysis**: Built-in coverage reporting with HTML output
- **Race Detection**: Built-in race condition detection
- **Benchmarking**: Performance testing with `go test -bench`

#### Continuous Integration

The test suite integrates seamlessly with CI/CD pipelines:

```yaml
# GitHub Actions example
- name: Run tests
  run: make test

- name: Run tests with coverage
  run: make test-coverage

- name: Run race detection
  run: make test-race
```

### Debugging

#### Using Delve (recommended)

1. **Install Delve**:
   ```bash
   go install github.com/go-delve/delve/cmd/dlv@latest
   ```

2. **Debug with Delve**:
   ```bash
   # Start debugger
   dlv debug . -- [command] [flags]
   
   # Example: Debug project build
   dlv debug . -- project build 1 --abc-file-dir ./testdata --output-dir ./output
   ```

   Common Delve commands:
   - `break main.main`: Set breakpoint at main function
   - `break pkg.FunctionName`: Set breakpoint at specific function
   - `continue`: Continue execution
   - `next`: Step over to next line
   - `step`: Step into function
   - `print variable`: Print variable value
   - `exit`: Quit debugger

#### Using GoLand

1. **Setting Up Debug Configuration for CLI Commands**
    - Click on "Add Configuration..." in the top toolbar
    - Click "+" and select "Go Build"
    - Configure the run configuration:
      - Name: `Debug Zupfmanager`
      - Run kind: `Directory`
      - Directory: Select the project root directory
      - Working directory: Select the project root directory
      - Program arguments: `project build 1 --abc-file-dir ./testdata --output-dir ./output`
      - Environment: `DEBUG=1`

2. **Setting Up Debug Configuration for API Server with Frontend Development**
    - Click on "Add Configuration..." in the top toolbar
    - Click "+" and select "Go Build"
    - Configure the run configuration:
      - Name: `Debug API with Frontend`
      - Run kind: `File`
      - Files: Select `main.go`
      - Working directory: Select the project root directory
      - Program arguments: `api --frontend frontend/dist`
      - Run after build: ✓ (checked)
    - **Important**: Do NOT pass `--debug-frontend` flag - just specify the frontend path
    - The auto-detection will find the frontend files

3. **Frontend Development with Hot Reload**
    - In a separate terminal, run:
      ```bash
      cd frontend
      npm run dev
      ```
    - This starts the Vite dev server on `http://localhost:5173`
    - Frontend changes will hot-reload automatically
    - The dev server proxies API calls to `http://localhost:8080`
    
    **Note**: When debugging in GoLand:
    - GoLand will serve the external frontend from `frontend/dist`
    - Vite dev server (`npm run dev`) provides hot reload during development
    - API endpoints are available at `http://localhost:8080/api`

4. **Using the Debugger**
    - Set breakpoints by clicking in the gutter next to the line numbers
    - Start debugging by clicking the bug icon or pressing `Shift + F9`
    - Use the debug toolbar to:
      - Step over (F8)
      - Step into (F7)
      - Step out (Shift + F8)
      - Resume program (F9)
      - Stop (Ctrl+F2)

5. **Debugging Features**
    - **Watches**: Add variables to watch in the "Watches" panel
    - **Variables**: Inspect all variables in the current scope
    - **Debug Console**: Execute code in the current context
    - **Evaluate Expression**: Select code and press Alt+F8 to evaluate
    - **Conditional Breakpoints**: Right-click a breakpoint to add conditions

6. **Remote Debugging**
    - Create a new "Go Remote" configuration
    - Start the application with Delve:
      ```bash
      dlv debug --headless --listen=:2345 --api-version=2 --accept-multiclient . -- api --frontend frontend/dist
      ```
    - Connect from GoLand using the remote configuration

7. **Debugging Tests**
    - Right-click on a test file or test function
    - Select "Debug 'Test...'"
    - Use the same debugging features as with the main application

#### Using VS Code

1. Install the Go extension for VS Code
2. Create or update `.vscode/launch.json`:
   ```json
   {
       "version": "0.2.0",
       "configurations": [
           {
               "name": "Debug Zupfmanager",
               "type": "go",
               "request": "launch",
               "mode": "auto",
               "program": "${workspaceFolder}",
               "args": ["project", "build", "1", "--abc-file-dir", "./testdata", "--output-dir", "./output"],
               "env": {
                   "DEBUG": "1"
               },
               "showLog": true
           }
       ]
   }
   ```
3. Set breakpoints in your code and press F5 to start debugging

### Testing

```bash
# Run all tests
make test

# Run specific test
go test -v ./... -run TestFunctionName

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration
```

### Database Management

```bash
# Generate database models (after schema changes)
make generate

# View database (requires sqlite3)
sqlite3 data/zupfmanager.db
```

### Common Development Tasks

#### Adding a New Command

1. Create a new file in `cmd/` (e.g., `cmd/mycommand.go`)
2. Define your command using Cobra
3. Register it in `cmd/root.go`
4. Run `make generate` to update documentation

#### Updating Dependencies

```bash
# Update all dependencies
go get -u ./...

# Update specific dependency
go get -u github.com/example/package

# Tidy up go.mod
go mod tidy
```

### Troubleshooting

- **Permission denied errors**: Try running with `sudo` or fix file permissions
- **Database issues**: Delete `data/zupfmanager.db` and restart the application
- **Zupfnoter not found**: Check that the server can run `node --version`. Unset `ZUPFNOTER_PATH` to use the bundled CLI.
- **Build failures**: Run `go clean -modcache` and try again

### Code Style

- Follow standard Go formatting: `gofmt -s -w .`
- Run `make lint` to check for style issues
- Document all exported functions and types
- Write tests for new functionality

## License
# License - This section describes the license for the Zupfmanager.

This project is licensed under the MIT License - see the LICENSE file for details.
