package models

import "time"

type Personne struct {
	Nom    string
	Prenom string
	Tele   string
	id     int
}

type Adherent struct {
	Personne_id Personne
	Personne    Personne
}

type Responsable struct {
	Personne_id int
	Personne    Personne
}
type Type_abonnement struct {
	Libelle string
	id      int
}

type Abonnement struct {
	DateDebut          time.Time
	DateFin            time.Time
	Type_abonnement_id Type_abonnement
	Adherent_id        Adherent
	id                 int
	Prix               int
}

type SubscriptionSummary struct {
	DateDebut      time.Time
	DateFin        time.Time
	Nom            string
	Prenom         string
	Tele           string
	Activites      string
	TypeAbonnement string
	Abonnement_id  uint64
	Responsable_id uint64
	Prix           int
}
