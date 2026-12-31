package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2025_08_14_170933_add_two_factor_column_to_users_table", Run: addTwoFactorColumnToUsersTable},
	{Name: "2026_01_27_000001_create_teams_table", Run: createTeamsTable},
	{Name: "2026_01_27_000002_add_current_team_id_to_users_table", Run: addCurrentTeamIDToUsersTable},
	{Name: "2026_11_12_124017_create_marketplace_foundation_tables", Run: createMarketplaceFoundationTables},
	{Name: "2026_11_13_030650_add_approved_display_name_to_publishers_table", Run: addApprovedDisplayNameToPublishersTable},
	{Name: "2026_11_17_180647_create_publisher_name_workflow_tables", Run: createPublisherNameWorkflowTables},
	{Name: "2026_11_28_131606_add_cover_image_to_listing_revisions_table", Run: addCoverImageToListingRevisionsTable},
}
