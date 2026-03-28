// Package notifications implements the Notification_Service.
// Requirements: 9.5
package notifications

import (
	"context"
	"fmt"
	"log"
	"time"

	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// NotificationService defines the business logic for the notifications module.
type NotificationService interface {
	// SendReminder creates a notification row with type="reminder" for the given user.
	// Requirement 9.5
	SendReminder(ctx context.Context, userID uint, message string) error

	// GetNotifications returns all unread notifications for the given user.
	GetNotifications(ctx context.Context, userID uint) ([]models.Notification, error)

	// MarkRead marks a notification as read, scoped to the owning user.
	MarkRead(ctx context.Context, notificationID, userID uint) error

	// SendDailyReminders checks all users who have not met their daily goal today
	// and sends a study reminder to each. Intended to be called by a background scheduler.
	// Requirement 9.5
	SendDailyReminders(ctx context.Context) error
}

type notificationService struct {
	db *gorm.DB
}

// NewNotificationService constructs a NotificationService backed by the given DB.
func NewNotificationService(db *gorm.DB) NotificationService {
	return &notificationService{db: db}
}

// SendReminder creates a Notification row with type="reminder". Requirement 9.5
func (s *notificationService) SendReminder(ctx context.Context, userID uint, message string) error {
	n := models.Notification{
		UserID:    userID,
		Type:      "reminder",
		Message:   message,
		Read:      false,
		CreatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&n).Error; err != nil {
		return fmt.Errorf("notifications: failed to create reminder: %w", err)
	}
	return nil
}

// GetNotifications returns all unread notifications for the given user.
func (s *notificationService) GetNotifications(ctx context.Context, userID uint) ([]models.Notification, error) {
	var notifications []models.Notification
	// Use backtick-quoted column name to avoid MySQL reserved word conflict with `read`
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND `read` = ?", userID, false).
		Order("created_at DESC").
		Find(&notifications).Error
	if err != nil {
		return nil, fmt.Errorf("notifications: failed to fetch notifications: %w", err)
	}
	return notifications, nil
}

// MarkRead marks a notification as read, scoped to the owning user to prevent
// cross-user modification.
func (s *notificationService) MarkRead(ctx context.Context, notificationID, userID uint) error {
	result := s.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("read", true)
	if result.Error != nil {
		return fmt.Errorf("notifications: failed to mark read: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("notifications: notification not found or not owned by user")
	}
	return nil
}

// SendDailyReminders finds all users who have not met their daily goal today and
// sends each a study reminder notification. Requirement 9.5
func (s *notificationService) SendDailyReminders(ctx context.Context) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	// Collect user IDs that have already met their goal today.
	var metUserIDs []uint
	err := s.db.WithContext(ctx).
		Model(&models.DailyGoalProgress{}).
		Where("date = ? AND goal_met = ?", today, true).
		Pluck("user_id", &metUserIDs).Error
	if err != nil {
		return fmt.Errorf("notifications: failed to query daily goal progress: %w", err)
	}

	// Fetch all user IDs.
	var allUserIDs []uint
	err = s.db.WithContext(ctx).
		Model(&models.User{}).
		Pluck("id", &allUserIDs).Error
	if err != nil {
		return fmt.Errorf("notifications: failed to query users: %w", err)
	}

	// Build a set of users who have met their goal.
	metSet := make(map[uint]struct{}, len(metUserIDs))
	for _, id := range metUserIDs {
		metSet[id] = struct{}{}
	}

	// Send reminders to users who have not met their goal.
	message := "Don't forget to complete your daily study goal! Keep your streak alive."
	var sendErr error
	for _, userID := range allUserIDs {
		if _, met := metSet[userID]; met {
			continue
		}
		if err := s.SendReminder(ctx, userID, message); err != nil {
			log.Printf("[notifications] failed to send reminder to user %d: %v", userID, err)
			sendErr = err // capture last error but continue sending to others
		}
	}
	return sendErr
}
