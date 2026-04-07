-- migrations/000001_create_submissions_table.down.sql
-- Rollback: Drop submissions table and indexes

DROP INDEX IF EXISTS idx_submissions_contest_user;
DROP INDEX IF EXISTS idx_submissions_verdict;
DROP INDEX IF EXISTS idx_submissions_created_at;
DROP INDEX IF EXISTS idx_submissions_contest_id;
DROP INDEX IF EXISTS idx_submissions_problem_id;
DROP INDEX IF EXISTS idx_submissions_user_id;
DROP TABLE IF EXISTS submissions;
