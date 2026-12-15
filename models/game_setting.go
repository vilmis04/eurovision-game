package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type Stage string

const (
	StageSemi1 Stage = "semi1"
	StageSemi2 Stage = "semi2"
	StageFinal Stage = "final"
)

// Stages lists every stage in the order a season runs them.
var Stages = []Stage{StageSemi1, StageSemi2, StageFinal}

func (s Stage) IsSemi() bool {
	return s == StageSemi1 || s == StageSemi2
}

const gameSettingID = 1

type GameSetting struct {
	ID             int64      `json:"-"`
	Year           int        `json:"year"`
	Stage          Stage      `json:"stage"`
	IsVotingActive bool       `json:"isVotingActive"`
	VotingEndsAt   *time.Time `json:"votingEndsAt"`
	CreatedAt      time.Time  `json:"-"`
	UpdatedAt      time.Time  `json:"-"`
}

func CurrentGameSetting(ctx context.Context) (GameSetting, error) {
	return model.Find[GameSetting](ctx, gameSettingID)
}

// IsVotingOpen enforces the deadline itself, so no scheduled job has to close voting.
func (s GameSetting) IsVotingOpen(now time.Time) bool {
	return s.IsVotingActive && (s.VotingEndsAt == nil || now.Before(*s.VotingEndsAt))
}

// IsFinalScored waits for every finalist's result, so the final's ranking never comes from unscored rows.
func (s GameSetting) IsFinalScored(now time.Time, finalists []Country) bool {
	if s.Stage != StageFinal || s.IsVotingOpen(now) {
		return false
	}

	for _, finalist := range finalists {
		if finalist.FinalPoints == nil {
			return false
		}
	}

	return true
}
