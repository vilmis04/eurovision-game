package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// GameSetting makes the settings row for 2026 with semi 1 open for voting. The row always exists (a migration
// inserts it), so tests Make it and save it over row 1 rather than Create it.
var GameSetting = factory.New(func(_ *factory.Faker) models.GameSetting {
	return models.GameSetting{
		ID:             1,
		Year:           2026,
		Stage:          models.StageSemi1,
		IsVotingActive: true,
	}
})

func SemiTwoStage(_ *factory.Faker, setting *models.GameSetting) {
	setting.Stage = models.StageSemi2
}

func FinalStage(_ *factory.Faker, setting *models.GameSetting) {
	setting.Stage = models.StageFinal
}

func VotingClosed(_ *factory.Faker, setting *models.GameSetting) {
	setting.IsVotingActive = false
}
