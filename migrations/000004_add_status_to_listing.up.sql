ALTER TABLE listing 
ADD COLUMN status TEXT NOT NULL DEFAULT 'ready'
CHECK (status IN ('pending','ready','reject'));

ALTER TABLE listing ALTER COLUMN status SET DEFAULT 'pending';

CREATE INDEX idx_listing_status ON listing(status);