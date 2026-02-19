package core

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bwl21/zupfmanager/internal/database"
	"github.com/bwl21/zupfmanager/internal/ent"
	"github.com/bwl21/zupfmanager/internal/ent/song"
)

const lastImportDirFile = ".zupfmanager_last_import_dir"

// importService implements ImportService interface
type importService struct {
	db       *database.Client
	settings SettingsService
}

// NewImportServiceWithDeps creates a new import service with dependencies
func NewImportServiceWithDeps(db *database.Client, settings SettingsService) ImportService {
	return &importService{
		db:       db,
		settings: settings,
	}
}

// ImportDirectory imports all ABC files from a directory
func (s *importService) ImportDirectory(ctx context.Context, directory string) ([]ImportResult, error) {
	files, err := filepath.Glob(filepath.Join(directory, "*.abc"))
	if err != nil {
		return nil, err
	}

	results := make([]ImportResult, 0, len(files))
	for _, file := range files {
		result := s.ImportFile(ctx, file)
		results = append(results, result)
	}

	// Check for missing songs: DB songs whose files are not in the import directory
	allDBSongs, dbErr := s.db.Song.Query().All(ctx)
	if dbErr == nil {
		importedFilenames := make(map[string]bool, len(files))
		for _, file := range files {
			importedFilenames[filepath.Base(file)] = true
		}

		var missingSongs []*Song
		for _, dbSong := range allDBSongs {
			if !importedFilenames[dbSong.Filename] {
				missingSongs = append(missingSongs, SongFromEnt(dbSong))
			}
		}

		if len(missingSongs) > 0 {
			songSvc := &songService{db: s.db}
			_ = songSvc.loadProjectAssociations(ctx, missingSongs)

			for _, ms := range missingSongs {
				results = append(results, ImportResult{
					Filename: ms.Filename,
					Title:    ms.Title,
					Action:   "missing",
					Projects: ms.Projects,
				})
			}
		}
	}

	// Save the directory as the most recent import directory
	if err := s.settings.Set(ctx, "last_import_path", directory); err != nil {
		// Log the error but don't fail the import
		fmt.Printf("Warning: failed to save last import directory: %v\n", err)
	}

	return results, nil
}

// ImportFile imports a single ABC file
func (s *importService) ImportFile(ctx context.Context, file string) ImportResult {
	filename := filepath.Base(file)
	result := ImportResult{Filename: filename}

	content, err := os.ReadFile(file)
	if err != nil {
		result.Error = err
		return result
	}

	metadata := s.parseABCMetadata(content)
	if metadata.Title == "" {
		result.Error = fmt.Errorf("no title found in file")
		return result
	}

	result.Title = metadata.Title

	// Check if song already exists
	existingSong, err := s.db.Song.Query().Where(song.Filename(filename)).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		result.Error = fmt.Errorf("failed to query song: %w", err)
		return result
	}

	if existingSong == nil {
		// Create new song
		_, err = s.db.Song.Create().
			SetTitle(metadata.Title).
			SetFilename(filename).
			SetGenre(metadata.Genre).
			SetCopyright(metadata.Copyright).
			SetTocinfo(metadata.Tocinfo).
			Save(ctx)
		if err != nil {
			result.Error = fmt.Errorf("failed to create song: %w", err)
			return result
		}
		result.Action = "created"
	} else {
		// Update existing song - only update fields that were found in the ABC file
		updateQuery := existingSong.Update().SetTitle(metadata.Title)
		
		// Only update optional fields if they were found in the ABC file
		if metadata.HasGenre {
			updateQuery = updateQuery.SetGenre(metadata.Genre)
		}
		if metadata.HasCopyright {
			updateQuery = updateQuery.SetCopyright(metadata.Copyright)
		}
		if metadata.HasTocinfo {
			updateQuery = updateQuery.SetTocinfo(metadata.Tocinfo)
		}
		
		changes := s.detectChanges(existingSong, metadata)
		if len(changes) > 0 {
			_, err = updateQuery.Save(ctx)
			if err != nil {
				result.Error = fmt.Errorf("failed to update song: %w", err)
				return result
			}
			result.Action = "updated"
			result.Changes = changes
		} else {
			result.Action = "unchanged"
		}
	}

	return result
}

// ABCMetadata represents metadata extracted from an ABC file
type ABCMetadata struct {
	Title          string
	Genre          string
	Copyright      string
	Tocinfo        string
	HasGenre       bool // Indicates if Genre was found in the file
	HasCopyright   bool // Indicates if Copyright was found in the file
	HasTocinfo     bool // Indicates if Tocinfo was found in the file
}

// parseABCMetadata extracts metadata from ABC file content
func (s *importService) parseABCMetadata(content []byte) ABCMetadata {
	var metadata ABCMetadata

	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "T:") {
			metadata.Title = strings.TrimSpace(strings.TrimPrefix(line, "T:"))
		} else if strings.HasPrefix(line, "Z:genre") {
			metadata.Genre = strings.TrimSpace(strings.TrimPrefix(line, "Z:genre"))
			metadata.HasGenre = true
		} else if strings.HasPrefix(line, "Z:copyright") {
			metadata.Copyright = strings.TrimSpace(strings.TrimPrefix(line, "Z:copyright"))
			metadata.HasCopyright = true
		} else if !metadata.HasTocinfo {
			// Check for C:M: patterns
			if strings.HasPrefix(line, "C:M: ") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:M: "))
				metadata.HasTocinfo = true
			} else if strings.HasPrefix(line, "C:M:") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:M:"))
				metadata.HasTocinfo = true
			} else if strings.HasPrefix(line, "C:M+T: ") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:M+T: "))
				metadata.HasTocinfo = true
			} else if strings.HasPrefix(line, "C:M+T:") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:M+T:"))
				metadata.HasTocinfo = true
			} else if strings.HasPrefix(line, "C:T+M: ") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:T+M: "))
				metadata.HasTocinfo = true
			} else if strings.HasPrefix(line, "C:T+M:") {
				metadata.Tocinfo = strings.TrimSpace(strings.TrimPrefix(line, "C:T+M:"))
				metadata.HasTocinfo = true
			}
		}
	}

	return metadata
}

// GetLastImportPath retrieves the last used import path from settings
func (s *importService) GetLastImportPath(ctx context.Context) (string, error) {
	return s.settings.Get(ctx, "last_import_path")
}

// detectChanges compares existing song with new metadata and returns list of changes
// Only reports changes for fields that were found in the ABC file
func (s *importService) detectChanges(existing *ent.Song, metadata ABCMetadata) []string {
	changes := make([]string, 0)

	if existing.Title != metadata.Title {
		changes = append(changes, fmt.Sprintf("title: %s -> %s", existing.Title, metadata.Title))
	}
	// Only report genre change if it was found in the ABC file
	if metadata.HasGenre && existing.Genre != metadata.Genre {
		changes = append(changes, fmt.Sprintf("genre: %s -> %s", existing.Genre, metadata.Genre))
	}
	// Only report copyright change if it was found in the ABC file
	if metadata.HasCopyright && existing.Copyright != metadata.Copyright {
		changes = append(changes, fmt.Sprintf("copyright: %s -> %s", existing.Copyright, metadata.Copyright))
	}
	// Only report tocinfo change if it was found in the ABC file
	if metadata.HasTocinfo && existing.Tocinfo != metadata.Tocinfo {
		changes = append(changes, fmt.Sprintf("tocinfo: %s -> %s", existing.Tocinfo, metadata.Tocinfo))
	}

	return changes
}


// GetLastImportDir retrieves the most recent import directory
func GetLastImportDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	
	stateFile := filepath.Join(homeDir, lastImportDirFile)
	content, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil // No previous import directory
		}
		return "", fmt.Errorf("failed to read last import directory: %w", err)
	}
	
	dir := strings.TrimSpace(string(content))
	// Verify the directory still exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return "", nil // Directory no longer exists
	}
	
	return dir, nil
}
