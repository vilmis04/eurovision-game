package models

import "time"

type Prediction struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"userId"`
	CountryID      int64     `json:"countryId"`
	Year           int       `json:"year"`
	PickedForFinal bool      `json:"pickedForFinal"`
	FinalPlace     *int      `json:"finalPlace"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"-"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Country *Country `json:"country,omitzero" model:"belongs_to"`
}

// SemiPicksLimit is how many countries a player may pick for the final in each semi-final.
const SemiPicksLimit = 10
