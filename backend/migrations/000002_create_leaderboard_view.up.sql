-- migrations/000002_create_leaderboard_view.up.sql
-- Create optimized leaderboard view using window functions

-- Leaderboard view: Fast query for contest standings
CREATE OR REPLACE VIEW leaderboard_view AS
WITH ranked_submissions AS (
  SELECT
    contest_id,
    user_id,
    problem_id,
    verdict,
    execution_time_ms,
    memory_used_kb,
    created_at,
    ROW_NUMBER() OVER (
      PARTITION BY contest_id, user_id, problem_id 
      ORDER BY created_at ASC
    ) as attempt_number,
    ROW_NUMBER() OVER (
      PARTITION BY contest_id, user_id, problem_id 
      ORDER BY CASE WHEN verdict = 'AC' THEN 0 ELSE 1 END, created_at ASC
    ) as problem_status_rank
  FROM submissions
  WHERE contest_id IS NOT NULL
),
problem_stats AS (
  SELECT
    contest_id,
    user_id,
    COUNT(DISTINCT problem_id) as problems_solved,
    SUM(CASE WHEN verdict = 'AC' THEN 1 ELSE 0 END) as ac_count,
    SUM(CASE WHEN verdict = 'WA' THEN 1 ELSE 0 END) as wa_count,
    SUM(CASE WHEN verdict = 'TLE' THEN 1 ELSE 0 END) as tle_count,
    SUM(execution_time_ms) FILTER (WHERE verdict = 'AC') as total_time_ms,
    MAX(created_at) FILTER (WHERE verdict = 'AC') as last_ac_time
  FROM ranked_submissions
  WHERE problem_status_rank = 1
  GROUP BY contest_id, user_id
)
SELECT
  ps.contest_id,
  ps.user_id,
  ps.problems_solved,
  ps.ac_count,
  ps.wa_count,
  ps.tle_count,
  ps.total_time_ms,
  ps.last_ac_time,
  RANK() OVER (PARTITION BY ps.contest_id ORDER BY ps.problems_solved DESC, ps.total_time_ms ASC) as rank
FROM problem_stats ps;

-- Index on the leaderboard query's common filters
CREATE INDEX idx_leaderboard_contest ON submissions(contest_id, verdict) WHERE verdict = 'AC';
