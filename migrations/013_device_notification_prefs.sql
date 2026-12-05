-- Per-device notification preferences: sound style and lock-screen privacy.
ALTER TABLE device_tokens
    ADD COLUMN IF NOT EXISTS sound_style TEXT NOT NULL DEFAULT 'waloop';

ALTER TABLE device_tokens
    ADD COLUMN IF NOT EXISTS hide_details BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE device_tokens
    DROP CONSTRAINT IF EXISTS device_tokens_sound_style_check;

ALTER TABLE device_tokens
    ADD CONSTRAINT device_tokens_sound_style_check
    CHECK (sound_style IN ('waloop', 'single', 'system'));
