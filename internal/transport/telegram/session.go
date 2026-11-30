package telegram

type userState int

const (
	stateIdle userState = iota
	stateWaitText
	stateWaitTime
)

type userSession struct {
	state userState
	text  string
}

func (h *ReminderHandler) setSession(chatID int64, session userSession) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sessions[chatID] = session
}

func (h *ReminderHandler) getSession(chatID int64) userSession {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.sessions[chatID]
}
func (h *ReminderHandler) deleteSession(chatID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.sessions, chatID)
}
