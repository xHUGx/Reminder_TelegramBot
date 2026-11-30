package telegram

import (
	"Reminder_TelegramBot/internal/domain"
	"errors"
	"fmt"
	"time"

	"github.com/go-telegram/bot/models"
)

// Единая клавиатура удаления для всех мест (создание, список, быстрое время)
func deleteReminderKeyboard(id int64) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "🗑 Удалить",
					CallbackData: fmt.Sprintf("delete_reminder:%d", id),
				},
			},
		},
	}
}

// Единое форматирование текста подтверждения
func reminderCreatedMsg(text string, notifyAt time.Time) string {
	return fmt.Sprintf("✅ Установлено напоминание: %s\n🕒 %s",
		text,
		notifyAt.Format("2006-01-02 15:04:05"),
	)
}

// Единый переводчик доменных ошибок в понятные ответы пользователю
func checkUserErrMsg(err error) string {
	switch {
	case errors.Is(err, domain.ErrNullText):
		return "Пустой текст напоминания"
	case errors.Is(err, domain.ErrReminderAtPast):
		return "Время напоминания установлено в прошлом"
	case errors.Is(err, domain.ErrNotFound):
		return "Напоминание не найдено"
	default:
		return "Произошла ошибка: " + err.Error()
	}
}
