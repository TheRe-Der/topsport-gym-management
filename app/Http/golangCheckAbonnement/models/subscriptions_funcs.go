package models

import (
	"database/sql"
)

func AlmostFinish(db *sql.DB) ([]SubscriptionSummary, error) {
	query := `SELECT
			ab.id,
			p.Nom,
			p.Prenom,
			p.Tele,
			COALESCE((
				SELECT GROUP_CONCAT(ac.Libelle SEPARATOR ', ')
				FROM participer pa
				INNER JOIN activites ac ON ac.id = pa.activite_id
				WHERE pa.adherent_id = ab.adherent_id
			), ''),
			ta.Libelle,
			ab.DateDebut,
			ab.DateFin,
			ab.Prix,
			ab.responsable_id
		FROM abonnements ab
		INNER JOIN adherents a ON a.id = ab.adherent_id
		INNER JOIN personne p ON p.id = a.id
		INNER JOIN type_abonnement ta ON ta.id = ab.typeAbonnement_id
		WHERE ab.DateDebut <= CURDATE()
		  AND ab.DateFin BETWEEN CURDATE()
		                     AND DATE_ADD(CURDATE(), INTERVAL 7 DAY)
		ORDER BY ab.DateFin ASC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscriptions := []SubscriptionSummary{}

	for rows.Next() {
		s := SubscriptionSummary{}

		err := rows.Scan(
			&s.Abonnement_id,
			&s.Nom,
			&s.Prenom,
			&s.Tele,
			&s.Activites,
			&s.TypeAbonnement,
			&s.DateDebut,
			&s.DateFin,
			&s.Prix,
			&s.Responsable_id,
		)
		if err != nil {
			return nil, err
		}

		subscriptions = append(subscriptions, s)

	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func Finished(db *sql.DB) ([]SubscriptionSummary, error) {
	query := `SELECT
			ab.id,
			p.Nom,
			p.Prenom,
			p.Tele,
			COALESCE((
				SELECT GROUP_CONCAT(ac.Libelle SEPARATOR ', ')
				FROM participer pa
				INNER JOIN activites ac ON ac.id = pa.activite_id
				WHERE pa.adherent_id = ab.adherent_id
			), ''),
			ta.Libelle,
			ab.DateDebut,
			ab.DateFin,
			ab.Prix,
			ab.responsable_id
		FROM abonnements ab
		INNER JOIN adherents a ON a.id = ab.adherent_id
		INNER JOIN personne p ON p.id = a.id
		INNER JOIN type_abonnement ta ON ta.id = ab.typeAbonnement_id
		WHERE ab.DateFin < CURDATE()
		ORDER BY ab.DateFin DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscriptions := []SubscriptionSummary{}

	for rows.Next() {
		s := SubscriptionSummary{}

		err := rows.Scan(
			&s.Abonnement_id,
			&s.Activites,
			&s.DateDebut,
			&s.DateFin,
			&s.Nom,
			&s.Prenom,
			&s.Responsable_id,
			&s.Prix,
			&s.Tele,
			&s.TypeAbonnement,
		)
		if err != nil {
			return nil, err
		}

		subscriptions = append(subscriptions, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}
