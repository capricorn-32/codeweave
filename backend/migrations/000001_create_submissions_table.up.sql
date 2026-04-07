-- migrations/000001_create_submissions_table.up.sql
-- Create submissions table with all required fields for judge verdicts

CREATE TABLE IF NOT EXISTS submissions (
  id SERIAL PRIMARY KEY,
  submission_uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
  user_id INTEGER NOT NULL,
  problem_id INTEGER NOT NULL,
  contest_id INTEGER,
  language VARCHAR(16) NOT NULL, -- 'cpp', 'python', etc.
  code TEXT NOT NULL,
  verdict VARCHAR(16), -- 'AC', 'WA', 'TLE', 'MLE', 'RE', null = pending
  execution_time_ms INTEGER,
  memory_used_kb INTEGER,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  
  -- Foreign key constraints (adjust based on your schema)
  -- FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  -- FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
  -- FOREIGN KEY (contest_id) REFERENCES contests(id) ON DELETE SET NULL,
  
  CONSTRAINT valid_language CHECK (language IN ('cpp', 'python', 'javascript', 'java', 'c')),
  CONSTRAINT valid_verdict CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE') OR verdict IS NULL)
);

-- Create indexes for fast lookups
CREATE INDEX idx_submissions_user_id ON submissions(user_id);
CREATE INDEX idx_submissions_problem_id ON submissions(problem_id);
CREATE INDEX idx_submissions_contest_id ON submissions(contest_id);
CREATE INDEX idx_submissions_created_at ON submissions(created_at DESC);
CREATE INDEX idx_submissions_verdict ON submissions(verdict) WHERE verdict IS NOT NULL;

-- Create composite index for contest leaderboard queries
CREATE INDEX idx_submissions_contest_user ON submissions(contest_id, user_id, created_at DESC);
