ALTER TABLE listing 
ADD COLUMN user_id UUID NOT NULL REFERENCES users(id)
ON DELETE CASCADE;

CREATE INDEX idx_listing_user_id ON listing(user_id);