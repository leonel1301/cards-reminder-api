-- Finish of the card face chosen in the app (metal, matte, waves...).
-- NULL means the user has not picked one and the app chooses it.
ALTER TABLE cards
    ADD COLUMN IF NOT EXISTS design TEXT;
