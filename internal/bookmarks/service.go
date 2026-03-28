// Package bookmarks implements the Bookmark & Notes Service.
// Requirements: 8.1, 8.2, 8.3, 8.4
package bookmarks

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// RevisionSheet is the structured view returned for a chapter's bookmarks and notes. Requirement 8.3
type RevisionSheet struct {
	ChapterID string            `json:"chapter_id"`
	Bookmarks []models.Bookmark `json:"bookmarks"`
	Notes     []models.Note     `json:"notes"`
}

// TagSearchResult holds notes and bookmarks matching a tag search. Requirement 8.4
type TagSearchResult struct {
	Tag       string            `json:"tag"`
	Notes     []models.Note     `json:"notes"`
	Bookmarks []models.Bookmark `json:"bookmarks"`
}

// BookmarkService defines the business logic for bookmarks and notes.
type BookmarkService interface {
	// CreateBookmark saves a bookmark with a content reference and timestamp. Requirement 8.1
	CreateBookmark(ctx context.Context, userID uint, contentType, contentID string) (*models.Bookmark, error)

	// CreateNote creates a new note with optional tags. Requirement 8.2
	CreateNote(ctx context.Context, userID uint, chapterID, body string, tags []string) (*models.Note, error)

	// UpdateNote edits an existing note owned by the user. Requirement 8.2
	UpdateNote(ctx context.Context, noteID, userID uint, body string, tags []string) (*models.Note, error)

	// DeleteNote removes a note owned by the user. Requirement 8.2
	DeleteNote(ctx context.Context, noteID, userID uint) error

	// GetRevisionSheet compiles bookmarks and notes for a chapter into a structured view. Requirement 8.3
	GetRevisionSheet(ctx context.Context, userID uint, chapterID string) (*RevisionSheet, error)

	// SearchByTag returns notes and bookmarks matching the given tag within 2s. Requirement 8.4
	SearchByTag(ctx context.Context, userID uint, tag string) (*TagSearchResult, error)
}

type bookmarkService struct {
	db *gorm.DB
}

// NewBookmarkService constructs a BookmarkService backed by the given DB.
func NewBookmarkService(db *gorm.DB) BookmarkService {
	return &bookmarkService{db: db}
}

// CreateBookmark persists a new Bookmark row. Requirement 8.1
func (s *bookmarkService) CreateBookmark(ctx context.Context, userID uint, contentType, contentID string) (*models.Bookmark, error) {
	bookmark := &models.Bookmark{
		UserID:      userID,
		ContentType: contentType,
		ContentID:   contentID,
	}
	if err := s.db.WithContext(ctx).Create(bookmark).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: failed to create bookmark: %w", err)
	}
	return bookmark, nil
}

// CreateNote persists a new Note row with JSON-encoded tags. Requirement 8.2
func (s *bookmarkService) CreateNote(ctx context.Context, userID uint, chapterID, body string, tags []string) (*models.Note, error) {
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, fmt.Errorf("bookmarks: failed to encode tags: %w", err)
	}

	note := &models.Note{
		UserID:    userID,
		ChapterID: chapterID,
		Body:      body,
		Tags:      string(tagsJSON),
	}
	if err := s.db.WithContext(ctx).Create(note).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: failed to create note: %w", err)
	}
	return note, nil
}

// UpdateNote edits the body and tags of an existing note owned by the user. Requirement 8.2
func (s *bookmarkService) UpdateNote(ctx context.Context, noteID, userID uint, body string, tags []string) (*models.Note, error) {
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, fmt.Errorf("bookmarks: failed to encode tags: %w", err)
	}

	var note models.Note
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("bookmarks: note not found")
		}
		return nil, fmt.Errorf("bookmarks: failed to fetch note: %w", err)
	}

	note.Body = body
	note.Tags = string(tagsJSON)
	if err := s.db.WithContext(ctx).Save(&note).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: failed to update note: %w", err)
	}
	return &note, nil
}

// DeleteNote removes a note owned by the user. Requirement 8.2
func (s *bookmarkService) DeleteNote(ctx context.Context, noteID, userID uint) error {
	result := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", noteID, userID).Delete(&models.Note{})
	if result.Error != nil {
		return fmt.Errorf("bookmarks: failed to delete note: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("bookmarks: note not found")
	}
	return nil
}

// GetRevisionSheet compiles all bookmarks and notes for a chapter into a structured view. Requirement 8.3
func (s *bookmarkService) GetRevisionSheet(ctx context.Context, userID uint, chapterID string) (*RevisionSheet, error) {
	var notes []models.Note
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND chapter_id = ?", userID, chapterID).
		Find(&notes).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: failed to fetch notes: %w", err)
	}

	var bookmarks []models.Bookmark
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND content_type = 'chapter' AND content_id = ?", userID, chapterID).
		Find(&bookmarks).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: failed to fetch bookmarks: %w", err)
	}

	return &RevisionSheet{
		ChapterID: chapterID,
		Bookmarks: bookmarks,
		Notes:     notes,
	}, nil
}

// SearchByTag returns notes and bookmarks matching the given tag within 2 seconds. Requirement 8.4
func (s *bookmarkService) SearchByTag(ctx context.Context, userID uint, tag string) (*TagSearchResult, error) {
	// Enforce 2-second latency requirement via context timeout.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Use JSON_CONTAINS for MySQL JSON column; fall back to LIKE for portability.
	tagJSON, _ := json.Marshal(tag)
	likePattern := fmt.Sprintf("%%\"%s\"%%", tag)

	var notes []models.Note
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND (JSON_CONTAINS(tags, ?) OR tags LIKE ?)", userID, string(tagJSON), likePattern).
		Find(&notes).Error; err != nil {
		return nil, fmt.Errorf("bookmarks: tag search failed: %w", err)
	}

	// Bookmarks don't have tags; return empty slice for consistency.
	return &TagSearchResult{
		Tag:       tag,
		Notes:     notes,
		Bookmarks: []models.Bookmark{},
	}, nil
}
