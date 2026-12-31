-- Run before deploying the independent VPN password field.
ALTER TABLE users ADD COLUMN IF NOT EXISTS auth_password TEXT NULL;
UPDATE users SET auth_password=mobile WHERE auth_password IS NULL;
