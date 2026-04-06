DROP INDEX IF EXISTS idx_tasks_scheduled_at;
DROP INDEX IF EXISTS idx_tasks_parent_id;
ALTER TABLE tasks DROP COLUMN IF EXISTS scheduled_at;
ALTER TABLE tasks DROP COLUMN IF EXISTS parent_id;
ALTER TABLE tasks DROP COLUMN IF EXISTS recurrence_rule_id;
DROP TABLE IF EXISTS recurrence_rules;