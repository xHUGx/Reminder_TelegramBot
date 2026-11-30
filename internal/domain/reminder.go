package domain

import (
	"errors"
	"time"
)

type ReminderStatus string

const (
	StatusPending ReminderStatus = "pending"
	StatusSent    ReminderStatus = "sent"
)

type Reminder struct {
	ID     int64
	ChatID int64
	Text   string
	Time   time.Time
	Status ReminderStatus
}

var (
	ErrNotFound       = errors.New("reminder not found")
	ErrNullText       = errors.New("reminder list is null")
	ErrReminderAtPast = errors.New("reminder at past")
)
