ALTER TABLE device_tokens
    ADD COLUMN IF NOT EXISTS reminder_hour SMALLINT NOT NULL DEFAULT 8;

ALTER TABLE device_tokens
    ADD CONSTRAINT device_tokens_reminder_hour_range
    CHECK (reminder_hour >= 0 AND reminder_hour <= 23);
