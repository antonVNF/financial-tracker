ALTER TABLE transactions DROP CONSTRAINT IF EXISTS fk_transactions_user;
ALTER TABLE transactions DROP COLUMN IF EXISTS user_id;