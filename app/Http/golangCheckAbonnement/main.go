package main

import (
	"database/sql"
	"log"

	"golangCheckAbonnement/database"
	"golangCheckAbonnement/models"
	"golangCheckAbonnement/telegram"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("something went wrong brother")
	}
	defer db.Close()

	updates, err := telegram.GetUpdates(0)
	if err != nil {
		log.Println("Telegram error:", err)
		return
	}

	for _, update := range updates {
		chatID := update.Message.Chat.ID
		registrationCode := update.Message.Text

		if chatID == 0 || len(registrationCode) != 32 {
			continue
		}

		err = telegram.SendMessage(
			chatID,
			"Your Telegram account has been registered successfully!",
		)
		if err != nil {
			log.Println("Confirmation message error:", err)
		}
	}
	err = SendSubscriptionNotifications(db)
	if err != nil {
		log.Fatal(err)
	}
}

func SendSubscriptionNotifications(db *sql.DB) error {
	almostExpired, err := models.AlmostFinish(db)
	if err != nil {
		return err
	}

	for _, s := range almostExpired {

		alreadySent, err := models.NotificationAlreadySent(
			db,
			s.Abonnement_id,
			"almost_expired",
		)
		if err != nil {
			log.Printf("Erreur de vérification de notification : %v", err)
			continue
		}

		if alreadySent {
			continue
		}

		chatID, err := models.GetTelegramChatID(db, s.Responsable_id)
		if err != nil {
			log.Printf("Impossible de trouver le compte Telegram du responsable %d : %v", s.Responsable_id, err)
			continue
		}

		message := telegram.AlmostExpiredMessage(
			s.Nom,
			s.Prenom,
			s.Tele,
			s.Activites,
			s.TypeAbonnement,
			s.DateFin,
		)

		if err := telegram.SendMessage(chatID, message); err != nil {
			log.Printf("Échec de l'envoi de la notification pour l'abonnement %d : %v", s.Abonnement_id, err)
		}

		if err := models.SaveNotification(db, s.Abonnement_id, "almost_expired"); err != nil {
			log.Printf("Impossible d'enregistrer la notification : %v", err)
		}
	}

	expired, err := models.Finished(db)
	if err != nil {
		return err
	}

	for _, s := range expired {
		alreadySent, err := models.NotificationAlreadySent(
			db,
			s.Abonnement_id,
			"expired",
		)
		if err != nil {
			log.Printf("Erreur de vérification de notification : %v", err)
			continue
		}

		if alreadySent {
			continue
		}

		chatID, err := models.GetTelegramChatID(db, s.Responsable_id)
		if err != nil {
			log.Printf("Impossible de trouver le compte Telegram du responsable %d : %v", s.Responsable_id, err)
			continue
		}

		message := telegram.ExpiredMessage(
			s.Nom,
			s.Prenom,
			s.Tele,
			s.Activites,
			s.TypeAbonnement,
			s.DateFin,
		)

		if err := telegram.SendMessage(chatID, message); err != nil {
			log.Printf("Échec de l'envoi de la notification pour l'abonnement %d : %v", s.Abonnement_id, err)
		}

		if err := models.SaveNotification(db, s.Abonnement_id, "expired"); err != nil {
			log.Printf("Impossible d'enregistrer la notification : %v", err)
		}
	}

	return nil
}
