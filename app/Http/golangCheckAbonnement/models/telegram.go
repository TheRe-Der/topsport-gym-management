package models

import (
	"database/sql"
	"fmt"
)

func RegisterTelegram(db *sql.DB, chatID int64, registrationCode string) error {
	query := `
		UPDATE responsables
		SET telegram_chat_id = ?, telegram_registration_code = NULL
		WHERE telegram_registration_code = ?
	`

	result, err := db.Exec(query, chatID, registrationCode)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("invalid or already used registration code")
	}

	return nil
}

func GetTelegramChatID(db *sql.DB, responsableID int) (int64, error) {
	query := `
        SELECT telegram_chat_id
        FROM responsables
        WHERE id = ?
          AND telegram_chat_id IS NOT NULL
    `

	var chatID int64

	err := db.QueryRow(query, responsableID).Scan(&chatID)
	if err != nil {
		return 0, err
	}

	return chatID, nil
}

func NotificationAlreadySent(db *sql.DB, abonnementID int, notificationType string) (bool, error) {
	query := `
        SELECT EXISTS (
            SELECT 1
            FROM telegram_notifications
            WHERE abonnement_id = ?
              AND notification_type = ?
        )
    `

	var exists bool

	err := db.QueryRow(query, abonnementID, notificationType).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func SaveNotification(db *sql.DB, abonnementID int, notifcationType string) error {
	query := `
        INSERT INTO telegram_notifications (
            abonnement_id,
            notification_type
        )
        VALUES (?, ?)
    `

	_, err := db.Exec(query, abonnementID, notifcationType)
	return err
}
