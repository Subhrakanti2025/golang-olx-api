DROP INDEX IF EXISTS idx_listing_status;

ALTER TABLE listing DROP COLUMN status;
