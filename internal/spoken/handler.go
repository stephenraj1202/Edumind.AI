package spoken

import (
	"encoding/json"
	"errors"
	"net/http"

	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for spoken English endpoints.
type Handler struct {
	svc SpokenEnglishService
}

// NewHandler constructs a spoken Handler.
func NewHandler(svc SpokenEnglishService) *Handler {
	return &Handler{svc: svc}
}

// SubmitAudio handles POST /spoken/submit.
// Accepts a multipart form with an "audio" file field.
// Returns 400 with a re-record prompt on empty or failed transcription. Requirement 6.1, 6.5
func (h *Handler) SubmitAudio(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized", "message": "missing user identity", "details": []any{},
		})
		return
	}

	file, header, err := c.Request.FormFile("audio")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "transcription_failed",
			"retry":   true,
			"message": "Could not transcribe audio. Please re-record.",
		})
		return
	}
	defer file.Close()

	audioData := make([]byte, header.Size)
	if _, err := file.Read(audioData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "transcription_failed",
			"retry":   true,
			"message": "Could not transcribe audio. Please re-record.",
		})
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		// Infer from filename extension
		name := header.Filename
		switch {
		case len(name) > 5 && name[len(name)-5:] == ".webm":
			mimeType = "audio/webm"
		case len(name) > 4 && name[len(name)-4:] == ".mp3":
			mimeType = "audio/mpeg"
		case len(name) > 4 && name[len(name)-4:] == ".wav":
			mimeType = "audio/wav"
		default:
			mimeType = "audio/webm"
		}
	}

	transcription, err := h.svc.TranscribeAudio(c.Request.Context(), audioData, mimeType)
	if err != nil {
		if errors.Is(err, ErrEmptyTranscription) || errors.Is(err, ErrTranscriptionFailed) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "transcription_failed",
				"retry":   true,
				"message": "Could not transcribe audio. Please re-record.",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error", "message": err.Error(), "details": []any{},
		})
		return
	}

	if transcription == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "transcription_failed",
			"retry":   true,
			"message": "Could not transcribe audio. Please re-record.",
		})
		return
	}

	// Analyze fluency via AI engine (Requirements 6.2, 6.3)
	scores, err := h.svc.AnalyzeFluency(c.Request.Context(), transcription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "analysis_failed", "message": err.Error(), "details": []any{},
		})
		return
	}

	// Serialize suggestions for DB storage
	suggestionsJSON, _ := json.Marshal(scores.Suggestions)

	// Persist session (Requirement 6.4)
	session := models.SpokenSession{
		Transcription: transcription,
		Pronunciation: scores.Pronunciation,
		Grammar:       scores.Grammar,
		Fluency:       scores.Fluency,
		Suggestions:   string(suggestionsJSON),
	}
	if err := h.svc.SaveSession(c.Request.Context(), userID, session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "save_failed", "message": err.Error(), "details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transcription": transcription,
		"session_id":    session.ID,
		"scores": gin.H{
			"pronunciation": scores.Pronunciation,
			"grammar":       scores.Grammar,
			"fluency":       scores.Fluency,
		},
		"suggestions": scores.Suggestions,
	})
}
