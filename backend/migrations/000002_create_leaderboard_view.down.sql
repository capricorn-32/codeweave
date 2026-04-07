-- migrations/000002_create_leaderboard_view.down.sql
-- Rollback: Drop leaderboard view and indexes

DROP INDEX IF EXISTS idx_leaderboard_contest;
DROP VIEW IF EXISTS leaderboard_view;
