package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_15_050924_create_game_settings_table", Run: createGameSettingsTable},
	{Name: "2026_12_15_050929_create_countries_table", Run: createCountriesTable},
	{Name: "2026_12_15_050933_create_predictions_table", Run: createPredictionsTable},
	{Name: "2026_12_15_050937_create_groups_table", Run: createGroupsTable},
	{Name: "2026_12_15_050942_create_group_user_table", Run: createGroupUserTable},
	{Name: "2026_12_15_050946_insert_game_settings_row", Run: insertGameSettingsRow},
}
