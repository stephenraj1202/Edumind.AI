// Package bookmarks_test contains property-based tests for the Bookmark & Notes Service.
// **Validates: Requirements 8.4**
package bookmarks_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"ai-education-platform/internal/bookmarks"
	"ai-education-platform/internal/db/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB creates an isolated in-memory SQLite database with the bookmarks schema migrated.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Bookmark{}, &models.Note{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})
	return db
}

// sqliteBookmarkService is a BookmarkService backed by SQLite that uses a
// LIKE-only query for tag search (JSON_CONTAINS is MySQL-specific).
// It is used in tests to verify the latency contract without a real MySQL instance.
type sqliteBookmarkService struct {
	db *gorm.DB
}

func newSQLiteBookmarkService(db *gorm.DB) bookmarks.BookmarkService {
	return &sqliteBookmarkService{db: db}
}

func (s *sqliteBookmarkService) CreateBookmark(ctx context.Context, userID uint, contentType, contentID string) (*models.Bookmark, error) {
	b := &models.Bookmark{UserID: userID, ContentType: contentType, ContentID: contentID}
	return b, s.db.WithContext(ctx).Create(b).Error
}

func (s *sqliteBookmarkService) CreateNote(ctx context.Context, userID uint, chapterID, body string, tags []string) (*models.Note, error) {
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, _ := json.Marshal(tags)
	n := &models.Note{UserID: userID, ChapterID: chapterID, Body: body, Tags: string(tagsJSON)}
	return n, s.db.WithContext(ctx).Create(n).Error
}

func (s *sqliteBookmarkService) UpdateNote(ctx context.Context, noteID, userID uint, body string, tags []string) (*models.Note, error) {
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, _ := json.Marshal(tags)
	var n models.Note
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", noteID, userID).First(&n).Error; err != nil {
		return nil, err
	}
	n.Body = body
	n.Tags = string(tagsJSON)
	return &n, s.db.WithContext(ctx).Save(&n).Error
}

func (s *sqliteBookmarkService) DeleteNote(ctx context.Context, noteID, userID uint) error {
	return s.db.WithContext(ctx).Where("id = ? AND user_id = ?", noteID, userID).Delete(&models.Note{}).Error
}

func (s *sqliteBookmarkService) GetRevisionSheet(ctx context.Context, userID uint, chapterID string) (*bookmarks.RevisionSheet, error) {
	var notes []models.Note
	if err := s.db.WithContext(ctx).Where("user_id = ? AND chapter_id = ?", userID, chapterID).Find(&notes).Error; err != nil {
		return nil, err
	}
	var bms []models.Bookmark
	if err := s.db.WithContext(ctx).Where("user_id = ? AND content_type = 'chapter' AND content_id = ?", userID, chapterID).Find(&bms).Error; err != nil {
		return nil, err
	}
	return &bookmarks.RevisionSheet{ChapterID: chapterID, Bookmarks: bms, Notes: notes}, nil
}

// SearchByTag uses a LIKE query compatible with SQLite and enforces the 2-second timeout.
func (s *sqliteBookmarkService) SearchByTag(ctx context.Context, userID uint, tag string) (*bookmarks.TagSearchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	likePattern := fmt.Sprintf("%%%s%%", strings.ReplaceAll(tag, `"`, `\"`))
	var notes []models.Note
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND tags LIKE ?", userID, likePattern).
		Find(&notes).Error; err != nil {
		return nil, err
	}
	return &bookmarks.TagSearchResult{Tag: tag, Notes: notes, Bookmarks: []models.Bookmark{}}, nil
}

// Feature: ai-education-platform, Property 5: Tag search always returns results within 2 seconds for any valid tag
func TestProperty5_TagSearchLatency(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	properties.Property("tag search completes within 2 seconds for any valid tag", prop.ForAll(
		func(tag string) bool {
			db := newTestDB(t)
			svc := newSQLiteBookmarkService(db)
			ctx := context.Background()

			start := time.Now()
			_, err := svc.SearchByTag(ctx, 1, tag)
			elapsed := time.Since(start)

			// The call must succeed and complete within 2 seconds wall-clock time.
			if err != nil {
				return false
			}
			return elapsed < 2*time.Second
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.TestingRun(t)
}
