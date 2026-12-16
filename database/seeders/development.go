package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

type seededEntry struct {
	name      string
	code      string
	stage     models.Stage
	semiOrder int
	artist    string
	song      string
}

// entries2026 are the 2026 contest's entries, copied from the old service's 0006_seed_countries_2026.sql. A
// semiOrder of 0 marks an automatic finalist.
var entries2026 = []seededEntry{
	{"Moldova", "md", models.StageSemi1, 1, "Satoshi", "Viva, Moldova!"},
	{"Sweden", "se", models.StageSemi1, 2, "FELICIA", "My System"},
	{"Croatia", "hr", models.StageSemi1, 3, "LELEK", "Andromeda"},
	{"Greece", "gr", models.StageSemi1, 4, "Akylas", "Ferto"},
	{"Portugal", "pt", models.StageSemi1, 5, "Bandidos do Cante", "Rosa"},
	{"Georgia", "ge", models.StageSemi1, 6, "Bzikebi", "On Replay"},
	{"Finland", "fi", models.StageSemi1, 7, "Linda Lampenius x Pete Parkkonen", "Liekinheitin"},
	{"Montenegro", "me", models.StageSemi1, 8, "Tamara Živković", "Nova Zora"},
	{"Estonia", "ee", models.StageSemi1, 9, "Vanilla Ninja", "Too Epic To Be True"},
	{"Israel", "il", models.StageSemi1, 10, "Noam Bettan", "Michelle"},
	{"Belgium", "be", models.StageSemi1, 11, "ESSYLA", "Dancing on the Ice"},
	{"Lithuania", "lt", models.StageSemi1, 12, "Lion Ceccah", "Sólo Quiero Más"},
	{"San Marino", "sm", models.StageSemi1, 13, "SENHIT", "Superstar"},
	{"Poland", "pl", models.StageSemi1, 14, "ALICJA", "Pray"},
	{"Serbia", "rs", models.StageSemi1, 15, "LAVINA", "Krah Mene"},
	{"Bulgaria", "bg", models.StageSemi2, 1, "DARA", "Bangaranga"},
	{"Azerbaijan", "az", models.StageSemi2, 2, "JIVA", "Just Go"},
	{"Romania", "ro", models.StageSemi2, 3, "Alexandra Căpitănescu", "Choke Me"},
	{"Luxembourg", "lu", models.StageSemi2, 4, "Eva Marija", "Mother Nature"},
	{"Czechia", "cz", models.StageSemi2, 5, "Daniel Zizka", "CROSSROADS"},
	{"Armenia", "am", models.StageSemi2, 6, "SIMÓN", "Paloma Rumba"},
	{"Switzerland", "ch", models.StageSemi2, 7, "Veronica Fusaro", "Alice"},
	{"Cyprus", "cy", models.StageSemi2, 8, "Antigoni", "JALLA"},
	{"Latvia", "lv", models.StageSemi2, 9, "Atvara", "Ēnā"},
	{"Australia", "au", models.StageSemi2, 10, "Delta Goodrem", "Exclipse"},
	{"Ukraine", "ua", models.StageSemi2, 11, "LELÉKA", "Ridnym"},
	{"Albania", "al", models.StageSemi2, 12, "Alis", "Nân"},
	{"Malta", "mt", models.StageSemi2, 13, "AIDAN", "Bella"},
	{"Norway", "no", models.StageSemi2, 14, "JONAS LOVV", "YA YA YA"},
	{"Austria", "at", models.StageFinal, 0, "COSMÓ", "Tanzschein"},
	{"France", "fr", models.StageFinal, 0, "Monroe", "Regarde !"},
	{"Germany", "de", models.StageFinal, 0, "Sarah Engels", "Fire"},
	{"Italy", "it", models.StageFinal, 0, "Sal Da Vinci", "Per Sempre Sì"},
	{"United Kingdom", "gb", models.StageFinal, 0, "LOOK MUM NO COMPUTER", "Eins, Zwei, Drei"},
}

var demoUsernames = []string{"anna", "ben", "carla", "dovydas"}

const seasonYear = 2026

// development loads the 2026 season with demo players, so `migrate:fresh --seed` gives a playable local game. Every
// demo player's password is "password".
func development(ctx context.Context) error {
	if err := openSemiOneVoting(ctx); err != nil {
		return err
	}

	semiOneCountries, err := insertEntries(ctx)
	if err != nil {
		return err
	}

	players, err := createPlayers(ctx)
	if err != nil {
		return err
	}

	if err := createGroups(ctx, players); err != nil {
		return err
	}

	return pickSemiOneCountries(ctx, players, semiOneCountries)
}

func openSemiOneVoting(ctx context.Context) error {
	_, err := model.Query[models.GameSetting]().WhereEq("id", 1).Update(ctx, db.Values{
		"year":             seasonYear,
		"stage":            models.StageSemi1,
		"is_voting_active": true,
		"voting_ends_at":   nil,
	})

	return err
}

func insertEntries(ctx context.Context) ([]models.Country, error) {
	countries := make([]models.Country, 0, len(entries2026))
	for _, entry := range entries2026 {
		country := models.Country{
			Year:      seasonYear,
			Name:      entry.name,
			Code:      entry.code,
			Stage:     entry.stage,
			Artist:    entry.artist,
			Song:      entry.song,
			IsInFinal: entry.stage == models.StageFinal,
		}
		if entry.semiOrder > 0 {
			country.SemiOrder = &entry.semiOrder
		}
		countries = append(countries, country)
	}

	if err := model.CreateMany(ctx, countries); err != nil {
		return nil, err
	}

	semiOneCountries := []models.Country{}
	for _, country := range countries {
		if country.Stage == models.StageSemi1 {
			semiOneCountries = append(semiOneCountries, country)
		}
	}

	return semiOneCountries, nil
}

func createPlayers(ctx context.Context) ([]models.User, error) {
	players := make([]models.User, 0, len(demoUsernames))
	for _, username := range demoUsernames {
		player, err := factories.User.Create(ctx, func(user *models.User) {
			user.Username = username
		})
		if err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	return players, nil
}

// createGroups gives anna a group with everyone and ben a smaller one, so the leaderboard filter has two choices.
func createGroups(ctx context.Context, players []models.User) error {
	everyone, err := factories.Group.For("owner", players[0]).Create(ctx, func(group *models.Group) {
		group.Name = "Eurovision fans"
	})
	if err != nil {
		return err
	}
	if err := model.Attach(ctx, &everyone, "members", players[1].ID, players[2].ID, players[3].ID); err != nil {
		return err
	}

	friends, err := factories.Group.For("owner", players[1]).Create(ctx, func(group *models.Group) {
		group.Name = "Office pool"
	})
	if err != nil {
		return err
	}

	return model.Attach(ctx, &friends, "members", players[2].ID)
}

// pickSemiOneCountries gives each demo player but the last a different set of Top 10 picks in semi 1.
func pickSemiOneCountries(ctx context.Context, players []models.User, semiOneCountries []models.Country) error {
	const picksPerPlayer = 10

	predictions := []models.Prediction{}
	for playerIndex, player := range players[:len(players)-1] {
		for pickIndex := range picksPerPlayer {
			country := semiOneCountries[(playerIndex*2+pickIndex)%len(semiOneCountries)]
			predictions = append(predictions, models.Prediction{
				UserID:         player.ID,
				CountryID:      country.ID,
				Year:           seasonYear,
				PickedForFinal: true,
			})
		}
	}

	return model.CreateMany(ctx, predictions)
}
