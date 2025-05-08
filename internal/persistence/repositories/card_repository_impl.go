package repositories

import (
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	databaseHandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gorm.io/gorm"
)

type cardRepository struct {
	db *gorm.DB
}

func NewCardRepository() repository.CardRepository {
	return &cardRepository{
		db: databaseHandler.GetDB(),
	}
}

// func (r *cardRepository) Create(card *models.Card) error {
// 	result := r.db.Create(card)
// 	return result.Error
// }

// func (r *cardRepository) Update(card *models.Card) error {
// 	result := r.db.Save(card)
// 	return result.Error
// }

// func (r *cardRepository) Delete(id uint64) error {
// 	result := r.db.Delete(&models.Card{}, id)
// 	return result.Error
// }

// func (r *cardRepository) FindByID(id uint64) (*models.Card, error) {
// 	var card models.Card
// 	result := r.db.First(&card, id)
// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
// 	return &card, nil
// }

// func (r *cardRepository) ListAll(companyID uint64) ([]models.Card, error) {
// 	var cards []models.Card
// 	result := r.db.Where("company_id = ?", companyID).Find(&cards)
// 	return cards, result.Error
// }

// func (r *cardRepository) ListCards(companyId uint64, userID uint64, startDate, endDate time.Time) ([]models.Card, error) {
// 	var cards []models.Card
// 	query := r.db.Model(&models.Card{})

// 	if companyId != 0 {
// 		query = query.Where("company_id = ?", companyId)
// 	}

// 	if userID > 0 {
// 		query = query.Joins("JOIN card_assigned_users ON cards.id = card_assigned_users.card_id").
// 			Where("card_assigned_users.user_id = ?", userID)
// 	}

// 	if !startDate.IsZero() {
// 		query = query.Where("created_at >= ?", startDate)
// 	}

// 	if !endDate.IsZero() {
// 		query = query.Where("created_at <= ?", endDate)
// 	}

// 	err := query.
// 		Preload("CardAssignedUsers.User.Profile").
// 		Preload("WorkSessions").
// 		Preload("Company").
// 		Find(&cards).Error

// 	if err != nil {
// 		return nil, err
// 	}

// 	for i := range cards {
// 		if len(cards[i].CardAssignedUsers) > 0 {
// 			cards[i].AssignedUser = cards[i].CardAssignedUsers[0].User
// 		}
// 	}
// 	return cards, nil
// }

// func (r *cardRepository) AddUserToCard(cardID uint64, userID uint64) error {
// 	cardAssignedUser := models.CardAssignedUsers{
// 		CardID: cardID,
// 		UserID: userID,
// 	}

// 	err := r.db.Where("card_id = ?", cardID).First(&cardAssignedUser).Error
// 	if err != nil {
// 		if errors.Is(err, gorm.ErrRecordNotFound) {
// 			cardAssignedUser = models.CardAssignedUsers{
// 				CardID: cardID,
// 				UserID: userID,
// 			}
// 			if err := r.db.Create(&cardAssignedUser).Error; err != nil {
// 				return fmt.Errorf("error creating assignment: %v", err)
// 			}
// 		} else {
// 			return fmt.Errorf("error retrieving assignment: %v", err)
// 		}
// 	} else {
// 		if cardAssignedUser.UserID != userID {
// 			if err := r.db.Model(&models.CardAssignedUsers{}).
// 				Where("card_id = ?", cardID).
// 				Update("user_id", userID).Error; err != nil {
// 				return fmt.Errorf("error updating assignment: %v", err)
// 			}
// 		}
// 	}
// 	return nil
// }

// func (r *cardRepository) RemoveUserFromCard(cardID uint64, userID uint64) error {
// 	result := r.db.Where("card_id = ? AND user_id = ?", cardID, userID).Delete(&models.CardAssignedUsers{})
// 	return result.Error
// }

// func (r *cardRepository) ListUsersByCard(cardID uint64) ([]models.User, error) {
// 	var users []models.User
// 	result := r.db.Joins("JOIN card_assigned_users ON users.id = card_assigned_users.user_id").
// 		Where("card_assigned_users.card_id = ?", cardID).
// 		Preload("Roles").
// 		Find(&users)

// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
// 	return users, nil
// }

// func (r *cardRepository) CreateWorkSession(session *models.CardWorkSession) error {
// 	return r.db.Create(session).Error
// }

// func (r *cardRepository) UpdateWorkSession(session *models.CardWorkSession) error {
// 	return r.db.Save(session).Error
// }

// func (r *cardRepository) FindActiveSession(userID uint64) (*models.CardWorkSession, error) {
// 	var session models.CardWorkSession
// 	err := r.db.Where("user_id = ? AND status = ?", userID, models.StatusActive).First(&session).Error
// 	if err == gorm.ErrRecordNotFound {
// 		return nil, nil
// 	}
// 	return &session, err
// }

// func (r *cardRepository) FindActiveSessionByCard(cardId uint64, userID uint64) (*models.CardWorkSession, error) {
// 	var session models.CardWorkSession
// 	err := r.db.Where("card_id = ? AND user_id = ? AND status = ?", cardId, userID, models.StatusActive).First(&session).Error
// 	if err == gorm.ErrRecordNotFound {
// 		return nil, nil
// 	}
// 	return &session, err
// }

// func (r *cardRepository) ListUserSessions(cardID uint64, userID uint64, startDate, endDate time.Time) ([]models.CardWorkSession, error) {
// 	var sessions []models.CardWorkSession
// 	query := r.db.Where("card_id = ?", cardID)
// 	if userID > 0 {
// 		query = query.Where("user_id = ?", userID)
// 	}
// 	if !startDate.IsZero() {
// 		query = query.Where("start_time >= ?", startDate)
// 	}
// 	if !endDate.IsZero() {
// 		query = query.Where("start_time <= ?", endDate)
// 	}
// 	err := query.Order("start_time desc").Preload("User").Find(&sessions).Error
// 	return sessions, err
// }

// func (r *cardRepository) CreateSessionEvent(event *models.WorkSessionEvent) error {
// 	return r.db.Create(event).Error
// }

// func (r *cardRepository) ListSessionEvents(sessionID uint64) ([]models.WorkSessionEvent, error) {
// 	var events []models.WorkSessionEvent
// 	err := r.db.Where("session_id = ?", sessionID).Order("event_timestamp").Find(&events).Error
// 	return events, err
// }

// func (r *cardRepository) UpdateDailySummary(summary *models.DailyWorkSummary) error {
// 	return r.db.Save(summary).Error
// }

// func (r *cardRepository) GetDailySummary(cardID uint64, userID uint64, date time.Time) (*models.DailyWorkSummary, error) {
// 	var summary models.DailyWorkSummary
// 	err := r.db.Where("card_id = ? AND user_id = ? AND work_date = ?", cardID, userID, date).First(&summary).Error
// 	if err == gorm.ErrRecordNotFound {
// 		return nil, nil
// 	}
// 	return &summary, err
// }

// func (r *cardRepository) GetUserWorkStats(cardID uint64, userID uint64, startDate, endDate time.Time) ([]models.DailyWorkSummary, error) {
// 	var summaries []models.DailyWorkSummary
// 	query := r.db.Where("card_id = ? AND user_id = ?", cardID, userID)
// 	if !startDate.IsZero() {
// 		query = query.Where("work_date >= ?", startDate)
// 	}
// 	if !endDate.IsZero() {
// 		query = query.Where("work_date <= ?", endDate)
// 	}
// 	err := query.Order("work_date").Find(&summaries).Error
// 	return summaries, err
// }

// func (r *cardRepository) GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.CardWorkSession, error) {
// 	var sessions []models.CardWorkSession
// 	query := r.db.Where("user_id = ?", userID)
// 	if !startDate.IsZero() {
// 		query = query.Where("start_time >= ?", startDate)
// 	}
// 	if !endDate.IsZero() {
// 		query = query.Where("start_time <= ?", endDate)
// 	}
// 	err := query.Order("start_time desc").Preload("User").Find(&sessions).Error
// 	return sessions, err
// }

// func (r *cardRepository) GetAllUsersTrackingHistory(startDate, endDate time.Time) ([]models.CardWorkSession, error) {
// 	var sessions []models.CardWorkSession
// 	query := r.db.Preload("User")

// 	if !startDate.IsZero() {
// 		query = query.Where("start_time >= ?", startDate)
// 	}
// 	if !endDate.IsZero() {
// 		query = query.Where("start_time <= ?", endDate)
// 	}

// 	err := query.Order("start_time desc").Find(&sessions).Error
// 	return sessions, err
// }
