package telegram

import (
	"Reminder_TelegramBot/internal/service"
	"context"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type ReminderHandler struct {
	service  *service.ReminderService
	bot      *bot.Bot
	mu       sync.RWMutex
	sessions map[int64]userSession
}

func NewReminderHandler(s *service.ReminderService) *ReminderHandler {
	return &ReminderHandler{
		service:  s,
		sessions: make(map[int64]userSession),
	}
}

func (h *ReminderHandler) SendNotification(ctx context.Context, chatId int64, message string) error {
	_, err := h.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatId,
		Text:      "<b>(!)НАПОМИНАНИЕ: </b>" + message,
		ParseMode: models.ParseModeHTML,
	})
	if err != nil {
		return err
	}
	return nil
}

func (h *ReminderHandler) SetBot(b *bot.Bot) {
	h.bot = b
}

func (h *ReminderHandler) RegisterCommands(b *bot.Bot) {
	//RegisterCommands commands
	b.RegisterHandler(bot.HandlerTypeMessageText, "/remind", bot.MatchTypePrefix, h.HandleNewRemind)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/list", bot.MatchTypePrefix, h.HandleGetList)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/delete", bot.MatchTypePrefix, h.HandleDelete)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "delete_reminder:", bot.MatchTypePrefix, h.HandleDeleteCallback)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.HandleStart)
	b.RegisterHandler(bot.HandlerTypeMessageText, "📋 Мои напоминания", bot.MatchTypeExact, h.HandleGetList)
	b.RegisterHandler(bot.HandlerTypeMessageText, "➕ Новое напоминание", bot.MatchTypeExact, h.HandleStartCreate)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "quick_time:", bot.MatchTypePrefix, h.HandleQuickTimeCallback)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "cancel_create", bot.MatchTypePrefix, h.HandleCancelCreatingCallback)

}
