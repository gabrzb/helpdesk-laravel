package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_234944_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_12_03_234948_create_tickets_table", Run: createTicketsTable},
	{Name: "2026_12_03_234953_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_03_234957_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_03_235132_add_api_token_to_users_table", Run: addAPITokenToUsersTable},
	{Name: "2026_12_04_000123_create_workflow_tables", Run: createWorkflowTables},
}
