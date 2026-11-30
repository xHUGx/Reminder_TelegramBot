package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *ReminderHandler) HandleDeleteCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil || cq.Message.Message == nil {
		return
	}

	// Обязательно гасим "часики" на кнопке у пользователя
	defer b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: cq.ID,
	})

	idStr := strings.TrimPrefix(cq.Data, "delete_reminder:")
	reminderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: cq.ID,
			Text:            "ошибка ID уведомления",
		})
		return
	}

	chatID := cq.Message.Message.Chat.ID
	msgID := cq.Message.Message.ID

	if err := h.service.DeleteReminder(ctx, reminderID, chatID); err != nil {
		b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: cq.ID,
			Text:            "ошибка удаления",
		})
		return
	}

	// Меняем текст сообщения и убираем кнопку (ReplyMarkup не передаём)
	b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID:    chatID,
		MessageID: msgID,
		Text:      fmt.Sprintf("🗑 Напоминание #%d удалено ", reminderID),
	})
}

func (h *ReminderHandler) HandleQuickTimeCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil || cq.Message.Message == nil {
		return
	}

	defer b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: cq.ID,
	})

	chatID := cq.Message.Message.Chat.ID
	userSession := h.getSession(chatID)
	msgID := cq.Message.Message.ID

	if userSession.state != stateWaitTime || userSession.text == "" {
		b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    chatID,
			MessageID: msgID,
			Text:      "Сессия устарела, начни заново",
		})
		return
	}

	timeOption := strings.TrimPrefix(cq.Data, "quick_time:")
	var reminderTime time.Time

	if timeOption == "tomorrow_10" {
		now := time.Now()
		reminderTime = time.Date(now.Year(), now.Month(), now.Day()+1, 10, 0, 0, 0, now.Location())
	} else {
		duration, err := time.ParseDuration(timeOption)
		if err != nil {
			return
		}
		reminderTime = time.Now().Add(duration)
	}

	reminder, err := h.service.CreateReminder(ctx, chatID, userSession.text, reminderTime)
	if err != nil {
		b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    chatID,
			MessageID: msgID,
			Text:      "Ошибка создания напоминания: " + err.Error(),
		})
		return
	}
	h.deleteSession(chatID)

	keyboard := deleteReminderKeyboard(reminder.ID)

	b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   msgID,
		Text:        reminderCreatedMsg(reminder.Text, reminder.Time),
		ReplyMarkup: keyboard,
	})

}

func (h *ReminderHandler) HandleCancelCreatingCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil || cq.Message.Message == nil {
		return
	}

	defer b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: cq.ID,
	})

	chatID := cq.Message.Message.Chat.ID
	msgID := cq.Message.Message.ID

	h.deleteSession(chatID)
	b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID:    chatID,
		MessageID: msgID,
		Text:      "Создание отменено",
	})
}
