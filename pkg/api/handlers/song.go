package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/bwl21/zupfmanager/pkg/api/models"
	"github.com/bwl21/zupfmanager/pkg/core"
	"github.com/gin-gonic/gin"
)

// SongHandler handles song-related API endpoints
type SongHandler struct {
	services *core.Services
}

// NewSongHandler creates a new song handler
func NewSongHandler(services *core.Services) *SongHandler {
	return &SongHandler{
		services: services,
	}
}

// ListSongs lists all songs, with optional pagination via ?page=&limit= query params
// @Summary List all songs
// @Description Get a list of all songs in the database. Supports optional pagination with page and limit query params.
// @Tags songs
// @Produce json
// @Param page query int false "Page number (1-based)" default(0)
// @Param limit query int false "Items per page" default(0)
// @Success 200 {object} models.SongListResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs [get]
func (h *SongHandler) ListSongs(c *gin.Context) {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")

	// If pagination params provided, use paginated query
	if pageStr != "" && limitStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			page = 1
		}
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			limit = 25
		}
		if limit > 200 {
			limit = 200
		}

		result, err := h.services.Song.ListPaginated(c.Request.Context(), page, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "failed to list songs",
				Message: err.Error(),
			})
			return
		}

		response := models.SongListResponse{
			Songs: make([]models.SongResponse, len(result.Songs)),
			Count: result.Total,
			Page:  result.Page,
			Limit: result.Limit,
		}

		for i, song := range result.Songs {
			response.Songs[i] = h.songToResponse(song)
		}

		c.JSON(http.StatusOK, response)
		return
	}

	// No pagination: return all songs
	songs, err := h.services.Song.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to list songs",
			Message: err.Error(),
		})
		return
	}

	response := models.SongListResponse{
		Songs: make([]models.SongResponse, len(songs)),
		Count: len(songs),
	}

	for i, song := range songs {
		response.Songs[i] = h.songToResponse(song)
	}

	c.JSON(http.StatusOK, response)
}

// songToResponse converts a core.Song to models.SongResponse
func (h *SongHandler) songToResponse(song *core.Song) models.SongResponse {
	songResponse := models.SongResponse{
		ID:        song.ID,
		Title:     song.Title,
		Filename:  song.Filename,
		Genre:     song.Genre,
		Copyright: song.Copyright,
		Tocinfo:   song.Tocinfo,
	}

	if song.Projects != nil {
		projectRefs := make([]models.ProjectReference, len(song.Projects))
		for j, proj := range song.Projects {
			projectRefs[j] = models.ProjectReference{
				ID:        proj.ID,
				Title:     proj.Title,
				ShortName: proj.ShortName,
			}
		}
		songResponse.Projects = projectRefs
	}

	return songResponse
}

// DeleteSong deletes a song by ID
// @Summary Delete a song
// @Description Delete a song from the database. The song must not be used in any projects.
// @Tags songs
// @Param id path int true "Song ID"
// @Success 200 {object} models.MessageResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse "Song is used in projects"
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id} [delete]
func (h *SongHandler) DeleteSong(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	err = h.services.Song.Delete(c.Request.Context(), id)
	if err != nil {
		// Check if it's a constraint error (song used in projects)
		if strings.Contains(err.Error(), "used in") && strings.Contains(err.Error(), "project") {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error:   "song in use",
				Message: err.Error(),
			})
			return
		}
		
		// Check if it's a not found error
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "song not found",
				Message: err.Error(),
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to delete song",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.MessageResponse{
		Message: "Song deleted successfully",
	})
}

// UpdateSong updates a song by ID
// @Summary Update a song
// @Description Update a song's fields (e.g. genre)
// @Tags songs
// @Accept json
// @Produce json
// @Param id path int true "Song ID"
// @Param request body models.UpdateSongRequest true "Update song request"
// @Success 200 {object} models.SongResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id} [put]
func (h *SongHandler) UpdateSong(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	var request models.UpdateSongRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
		})
		return
	}

	// Build update map from request
	updates := make(map[string]interface{})
	if request.Genre != nil {
		updates["genre"] = request.Genre
	}
	if request.Copyright != nil {
		updates["copyright"] = request.Copyright
	}
	if request.Tocinfo != nil {
		updates["tocinfo"] = request.Tocinfo
	}

	song, err := h.services.Song.UpdateMetadata(c.Request.Context(), id, updates)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "song not found",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to update song",
			Message: err.Error(),
		})
		return
	}

	response := models.SongResponse{
		ID:        song.ID,
		Title:     song.Title,
		Filename:  song.Filename,
		Genre:     song.Genre,
		Copyright: song.Copyright,
		Tocinfo:   song.Tocinfo,
	}

	c.JSON(http.StatusOK, response)
}

// GeneratePreview generates preview PDFs for a song
// @Summary Generate preview PDFs
// @Description Generate preview PDFs for a specific song
// @Tags songs
// @Accept json
// @Produce json
// @Param id path int true "Song ID"
// @Param request body models.GeneratePreviewRequest true "Preview generation request"
// @Success 200 {object} models.GeneratePreviewResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id}/generate-preview [post]
func (h *SongHandler) GeneratePreview(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	var request models.GeneratePreviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
		})
		return
	}

	// Set the song ID from the URL parameter
	coreRequest := core.GeneratePreviewRequest{
		SongID:     id,
		AbcFileDir: request.AbcFileDir,
		Config:     request.Config,
	}

	result, err := h.services.Song.GeneratePreview(c.Request.Context(), coreRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to generate preview",
			Message: err.Error(),
		})
		return
	}

	response := models.GeneratePreviewResponse{
		PDFFiles:   result.PDFFiles,
		PreviewDir: result.PreviewDir,
	}

	c.JSON(http.StatusOK, response)
}

// ListPreviewPDFs lists available preview PDFs for a song
// @Summary List preview PDFs
// @Description Get a list of available preview PDFs for a song
// @Tags songs
// @Produce json
// @Param id path int true "Song ID"
// @Success 200 {object} models.PreviewPDFListResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id}/preview-pdfs [get]
func (h *SongHandler) ListPreviewPDFs(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	pdfs, err := h.services.Song.ListPreviewPDFs(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to list preview PDFs",
			Message: err.Error(),
		})
		return
	}

	response := models.PreviewPDFListResponse{
		PDFs:  make([]models.PreviewPDFResponse, len(pdfs)),
		Count: len(pdfs),
	}

	for i, pdf := range pdfs {
		response.PDFs[i] = models.PreviewPDFResponse{
			Filename:  pdf.Filename,
			Size:      pdf.Size,
			CreatedAt: pdf.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, response)
}

// GetPreviewPDF serves a preview PDF file
// @Summary Get preview PDF
// @Description Download or view a specific preview PDF file
// @Tags songs
// @Produce application/pdf
// @Param id path int true "Song ID"
// @Param filename path string true "PDF filename"
// @Param abc_file_dir query string true "ABC file directory"
// @Success 200 {file} application/pdf
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id}/preview-pdf/{filename} [get]
func (h *SongHandler) GetPreviewPDF(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	filename := c.Param("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "missing filename",
			Message: "filename parameter is required",
		})
		return
	}

	abcFileDir := c.Query("abc_file_dir")
	if abcFileDir == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "missing abc_file_dir",
			Message: "abc_file_dir query parameter is required",
		})
		return
	}

	filePath, err := h.services.Song.GetPreviewPDFFromDir(c.Request.Context(), id, filename, abcFileDir)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "PDF not found",
			Message: err.Error(),
		})
		return
	}

	// Serve the PDF file
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "inline; filename=\""+filename+"\"")
	c.File(filePath)
}

// CleanupPreviewPDFs removes all preview PDFs for a song
// @Summary Cleanup preview PDFs
// @Description Remove all preview PDFs for a specific song
// @Tags songs
// @Produce json
// @Param id path int true "Song ID"
// @Success 200 {object} models.MessageResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id}/preview-pdfs [delete]
func (h *SongHandler) CleanupPreviewPDFs(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	err = h.services.Song.CleanupPreviewPDFs(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to cleanup preview PDFs",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.MessageResponse{
		Message: "Preview PDFs deleted successfully",
	})
}

// GetSong gets a song by ID
// @Summary Get song by ID
// @Description Get a specific song by its ID
// @Tags songs
// @Produce json
// @Param id path int true "Song ID"
// @Success 200 {object} models.SongResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/{id} [get]
func (h *SongHandler) GetSong(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid song ID",
			Message: "song ID must be a number",
		})
		return
	}

	song, err := h.services.Song.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "song not found",
			Message: err.Error(),
		})
		return
	}

	response := models.SongResponse{
		ID:        song.ID,
		Title:     song.Title,
		Filename:  song.Filename,
		Genre:     song.Genre,
		Copyright: song.Copyright,
		Tocinfo:   song.Tocinfo,
	}

	c.JSON(http.StatusOK, response)
}

// SearchSongs searches for songs
// @Summary Search songs
// @Description Search for songs by query string. By default searches in both title and filename. Use specific parameters to limit search scope.
// @Tags songs
// @Produce json
// @Param q query string true "Search query"
// @Param title query bool false "Search only in title"
// @Param filename query bool false "Search only in filename"
// @Param genre query bool false "Search only in genre"
// @Success 200 {object} models.SongListResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/songs/search [get]
func (h *SongHandler) SearchSongs(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "missing search query",
			Message: "query parameter 'q' is required",
		})
		return
	}

	// Parse search options
	searchTitle := c.Query("title") == "true"
	searchFilename := c.Query("filename") == "true"
	searchGenre := c.Query("genre") == "true"

	var songs []*core.Song
	var err error

	// If no specific search fields are specified, use default search (title + filename)
	if !searchTitle && !searchFilename && !searchGenre {
		songs, err = h.services.Song.Search(c.Request.Context(), query)
	} else {
		// Use advanced search with specific options
		options := core.SearchOptions{
			SearchTitle:    searchTitle,
			SearchFilename: searchFilename,
			SearchGenre:    searchGenre,
		}
		songs, err = h.services.Song.SearchAdvanced(c.Request.Context(), query, options)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "search failed",
			Message: err.Error(),
		})
		return
	}

	response := models.SongListResponse{
		Songs: make([]models.SongResponse, len(songs)),
		Count: len(songs),
	}

	for i, song := range songs {
		response.Songs[i] = h.songToResponse(song)
	}

	c.JSON(http.StatusOK, response)
}
