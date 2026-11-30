package service

import (
	"context"
	"log"
	"time"
)

type Notifier interface {
	SendNotification(ctx context.Context, chatId int64, message string) error
}

const autoDeleteTimer = 1 * time.Hour

type ReminderScheduler struct {
	repo     ReminderRepository
	notifier Notifier
	interval time.Duration
}

func NewReminderScheduler(repo ReminderRepository, notifier Notifier, interval time.Duration) *ReminderScheduler {
	return &ReminderScheduler{
		repo:     repo,
		notifier: notifier,
		interval: interval,
	}
}

func (s *ReminderScheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	cleanupTicker := time.NewTicker(autoDeleteTimer)
	defer cleanupTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Планировщик уведомлений остановлен")
			return
		case <-ticker.C:
			s.checkAndSend(ctx)
		case <-cleanupTicker.C:
			cutoff := time.Now().Add(-24 * time.Hour)
			if _, err := s.repo.DeleteOldSent(ctx, cutoff); err != nil {
				log.Printf("Ошибка очистки старых напоминаний: %v", err)
			}
		}

	}
}

func (s *ReminderScheduler) checkAndSend(ctx context.Context) {
	pendingReminders, err := s.repo.GetPending(ctx)
	if err != nil {
		log.Println("ошибка получения активных напоминаний:", err)
		return
	}
	now := time.Now()

	for _, reminder := range pendingReminders {
		if !now.Before(reminder.Time) {
			err := s.notifier.SendNotification(ctx, reminder.ChatID, reminder.Text)
			if err != nil {
				log.Println("ошибка отправки напоминания:", err)
				continue
			}
			err = s.repo.MarkAsSent(ctx, reminder.ID)
			if err != nil {
				log.Println("ошибка отметки сообщения как выполненого:", err)
				continue
			}
		} else {
			continue
		}
	}
}

func (s *ReminderScheduler) checkAndDelete(ctx context.Context) {
	pendingReminders, err := s.repo.GetPending(ctx)
	if err != nil {
		log.Println("ошибка получения активных напоминаний:", err)
		return
	}
	now := time.Now()

	for _, reminder := range pendingReminders {
		if !now.Before(reminder.Time) {
			err := s.notifier.SendNotification(ctx, reminder.ChatID, reminder.Text)
			if err != nil {
				log.Println("ошибка отправки напоминания:", err)
				continue
			}
			err = s.repo.MarkAsSent(ctx, reminder.ID)
			if err != nil {
				log.Println("ошибка отметки сообщения как выполненого:", err)
				continue
			}
		} else {
			continue
		}
	}
}
