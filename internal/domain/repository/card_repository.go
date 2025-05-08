package repository

type CardRepository interface {
	// Create(card *models.Card) error
	// Update(card *models.Card) error
	// Delete(id uint64) error
	// FindByID(id uint64) (*models.Card, error)
	// ListAll(companyId uint64) ([]models.Card, error)
	// ListCards(companyId uint64, userID uint64, startDate, endDate time.Time) ([]models.Card, error)

	// AddUserToCard(cardID uint64, userID uint64) error
	// RemoveUserFromCard(cardID uint64, userID uint64) error
	// ListUsersByCard(cardID uint64) ([]models.User, error)

	// CreateWorkSession(session *models.CardWorkSession) error
	// UpdateWorkSession(session *models.CardWorkSession) error
	// FindActiveSession(userID uint64) (*models.CardWorkSession, error)
	// FindActiveSessionByCard(cardId uint64, userID uint64) (*models.CardWorkSession, error)
	// ListUserSessions(cardID uint64, userID uint64, startDate, endDate time.Time) ([]models.CardWorkSession, error)

	// CreateSessionEvent(event *models.WorkSessionEvent) error
	// ListSessionEvents(sessionID uint64) ([]models.WorkSessionEvent, error)

	// UpdateDailySummary(summary *models.DailyWorkSummary) error
	// GetDailySummary(cardID uint64, userID uint64, date time.Time) (*models.DailyWorkSummary, error)
	// GetUserWorkStats(cardID uint64, userID uint64, startDate, endDate time.Time) ([]models.DailyWorkSummary, error)
	// GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.CardWorkSession, error)
	// GetAllUsersTrackingHistory(startDate, endDate time.Time) ([]models.CardWorkSession, error)
}
