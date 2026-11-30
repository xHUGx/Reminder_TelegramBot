package telegram

import (
	"Reminder_TelegramBot/internal/domain"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *ReminderHandler) HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	menu := &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{
				{Text: "➕ Новое напоминание"},
				{Text: "📋 Мои напоминания"},
			},
		},
		ResizeKeyboard: true,
		IsPersistent:   true,
	}
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "Добро пожаловать! Выберите действие в меню ниже:",
		ReplyMarkup: menu,
	})

}

func (h *ReminderHandler) HandleStartCreate(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	h.setSession(update.Message.Chat.ID, userSession{state: stateWaitText})

	keyboard := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "❌ Отмена",
					CallbackData: "cancel_create",
				},
			},
		},
	}
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "📝 О чём напомнить? Напиши текст задачи:",
		ReplyMarkup: keyboard,
	})
}

func (h *ReminderHandler) HandleNewRemind(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	messageParts := strings.SplitN(update.Message.Text, " ", 3)
	if len(messageParts) < 3 {
		SendBotMsg(ctx, b, update, "Формат сообщения должен быть таким: </действие> <интервал> <текст>")
		return
	}
	delay, err := time.ParseDuration(messageParts[1])
	reminderTime := time.Now().Add(delay)

	if err != nil {
		SendBotMsg(ctx, b, update, "Неверно указано время. Используй формат вроде 10s, 15m или 1h")
		return
	}
	reminder, err := h.service.CreateReminder(ctx, update.Message.Chat.ID, messageParts[2], reminderTime)
	keyboard := deleteReminderKeyboard(reminder.ID)
	checkUserErrMsg(err)

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        reminderCreatedMsg(reminder.Text, reminderTime),
		ReplyMarkup: keyboard,
	})
}

func (h *ReminderHandler) HandleDelete(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	reminderId := strings.TrimSpace(strings.TrimPrefix(update.Message.Text, "/delete"))
	if reminderId == "" {
		SendBotMsg(ctx, b, update, "Укажите ID напоминания, например /delete 5")
		return
	}

	id, err := strconv.ParseInt(reminderId, 10, 64)
	if err != nil {
		SendBotMsg(ctx, b, update, "ID должен быть числом")
		return
	}
	err = h.service.DeleteReminder(ctx, id, update.Message.Chat.ID)
	if errors.Is(err, domain.ErrNotFound) {
		SendBotMsg(ctx, b, update, "Напоминание не найдено")
		return
	} else if err != nil {
		SendBotMsg(ctx, b, update, "Ошибка при удалении")
		return
	}
	SendBotMsg(ctx, b, update, "✅ Напоминание удалено")
}

func (h *ReminderHandler) HandleGetList(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	remindersList, err := h.service.GetPendingReminders(ctx)
	if err != nil {
		SendBotMsg(ctx, b, update, err.Error())
		return
	}
	if len(remindersList) == 0 {
		SendBotMsg(ctx, b, update, "Нет активных напоминаний")
		return
	}
	for _, reminder := range remindersList {
		kb := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{
						Text:         "🗑 Удалить",
						CallbackData: fmt.Sprintf("delete_reminder:%d", reminder.ID),
					},
				},
			},
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text: fmt.Sprintf("#%d — %s\n🕒 %s",
				reminder.ID,
				reminder.Text,
				reminder.Time.Format("2006-01-02 15:04:05"),
			),
			ReplyMarkup: kb,
		})
	}

}

func (h *ReminderHandler) HandleDefault(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	chatID := update.Message.Chat.ID
	userSession := h.getSession(chatID)

	//Обработка состояние создлания уведомлений
	switch userSession.state {
	case stateWaitText:
		userSession.text = update.Message.Text
		userSession.state = stateWaitTime
		h.setSession(chatID, userSession)

		inlineKB := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{Text: "Через 15 мин", CallbackData: "quick_time:15m"},
					{Text: "Через 1 час", CallbackData: "quick_time:1h"},
				},
				{
					{Text: "Через 3 часа", CallbackData: "quick_time:3h"},
					{Text: "Завтра в 10:00", CallbackData: "quick_time:tomorrow_10"},
				},
			},
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        "⏰ Когда напомнить? Выбери быстрый вариант или напиши интервал (например, 20m или 2h)",
			ReplyMarkup: inlineKB,
		})
	case stateWaitTime:
		notifyTime, err := time.ParseDuration(update.Message.Text)
		if err != nil {
			SendBotMsg(ctx, b, update, "Формат времени: 15m, 1h,..")
			return
		}
		reminderTime := time.Now().Add(notifyTime)
		reminder, err := h.service.CreateReminder(ctx, chatID, userSession.text, reminderTime)
		checkUserErrMsg(err)
		h.deleteSession(chatID)

		keyboard := deleteReminderKeyboard(reminder.ID)
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        reminderCreatedMsg(reminder.Text, reminderTime),
			ReplyMarkup: keyboard,
		})
	case stateIdle:
		SendBotMsg(ctx, b, update, "Неизвестная команда")
	}
}

func SendBotMsg(ctx context.Context, b *bot.Bot, update *models.Update, message string) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   message,
	})
}
