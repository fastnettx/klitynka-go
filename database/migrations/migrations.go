package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_18_000001_create_domain_tables", Run: createDomainTables},
	{Name: "2026_12_18_000002_create_access_and_attachments_tables", Run: createAccessAndAttachmentsTables},
	{Name: "2026_12_21_000001_create_puzzle_tables", Run: createPuzzleTables},
	{Name: "2026_12_27_000001_create_conversation_tables", Run: createConversationTables},
	{Name: "2026_12_28_000001_add_free_learning_columns", Run: addFreeLearningColumns},
	{Name: "2026_12_29_000001_add_teacher_application_requirements", Run: addTeacherApplicationRequirements},
	{Name: "2026_12_30_000001_create_nmt_tables", Run: createNmtTables},
	{Name: "2026_12_31_000001_add_scale_to_nmt_attempts", Run: addScaleToNmtAttempts},
	{Name: "2027_01_01_000001_create_nmt_coefficients_table", Run: createNmtCoefficientsTable},
}
