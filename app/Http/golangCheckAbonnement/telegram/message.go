package telegram

import (
	"fmt"
	"time"
)

func AlmostExpiredMessage(
	nom string,
	prenom string,
	telephone string,
	activites string,
	typeAbonnement string,
	dateFin time.Time,
) string {
	return fmt.Sprintf("⚠️ ALERTE : Abonnement bientôt expiré\n\n"+
		"👤 Adhérent : %s %s\n"+
		"📞 Téléphone : %s\n"+
		"🏃 Activités : %s\n"+
		"📋 Type d'abonnement : %s\n"+
		"📅 Date d'expiration : %s\n\n"+
		"Veuillez contacter l'adhérent pour renouveler son abonnement.",
		nom,
		prenom,
		telephone,
		activites,
		typeAbonnement,
		dateFin.Format("02/01/2006"))
}

func ExpiredMessage(
	nom string,
	prenom string,
	telephone string,
	activites string,
	typeAbonnement string,
	dateFin time.Time,
) string {
	return fmt.Sprintf("🔴 ALERTE : Abonnement expiré\n\n"+
		"👤 Adhérent : %s %s\n"+
		"📞 Téléphone : %s\n"+
		"🏃 Activités : %s\n"+
		"📋 Type d'abonnement : %s\n"+
		"📅 Date d'expiration : %s\n\n"+
		"Veuillez contacter l'adhérent pour renouveler son abonnement.",
		nom,
		prenom,
		telephone,
		activites,
		typeAbonnement,
		dateFin.Format("02/01/2006"))
}
