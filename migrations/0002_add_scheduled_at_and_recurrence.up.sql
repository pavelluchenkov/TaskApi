
ALTER TABLE tasks ADD COLUMN scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE tasks ADD COLUMN parent_id BIGINT REFERENCES tasks(id) ON DELETE CASCADE;
ALTER TABLE tasks ADD COLUMN recurrence_rule_id BIGINT;

CREATE TABLE recurrence_rules (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(20) NOT NULL, 
    interval_days INTEGER,     
    month_day INTEGER,        
    specific_dates TEXT[],      
    parity VARCHAR(5),         
    end_date DATE,              
    repeat_count INTEGER,       
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_parent_id ON tasks(parent_id);
CREATE INDEX idx_tasks_scheduled_at ON tasks(scheduled_at);