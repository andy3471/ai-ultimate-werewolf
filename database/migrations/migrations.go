package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_30_000000_create_games_table", Run: createGamesTable},
	{Name: "2026_12_30_000001_create_players_table", Run: createPlayersTable},
	{Name: "2026_12_30_000002_create_game_events_table", Run: createGameEventsTable},
	{Name: "2026_12_30_020000_prepare_existing_database", Run: prepareExistingDatabase},
	{Name: "2026_12_31_000000_add_name_to_games_table", Run: addNameToGamesTable},
	{Name: "2026_12_31_000001_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_31_000002_add_human_seats_to_players_table", Run: addHumanSeatsToPlayersTable},
	{Name: "2026_12_31_000003_add_setting_and_keeper_to_games_table", Run: addSettingAndKeeperToGamesTable},
	{Name: "2026_12_31_000004_add_role_state_to_players_table", Run: addRoleStateToPlayersTable},
	{Name: "2026_12_31_000005_create_game_votes_table", Run: createGameVotesTable},
	{Name: "2026_12_31_000006_create_game_keeper_decisions_table", Run: createGameKeeperDecisionsTable},
	{Name: "2026_12_31_000007_create_game_share_links_table", Run: createGameShareLinksTable},
	{Name: "2026_12_31_000008_add_setup_roles_to_games_table", Run: addSetupRolesToGamesTable},
	{Name: "2026_12_31_000009_add_day_state_to_games_table", Run: addDayStateToGamesTable},
	{Name: "2026_12_31_000010_add_auto_fill_ai_to_games_table", Run: addAutoFillAIToGamesTable},
}
