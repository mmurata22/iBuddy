ALTER TABLE users MODIFY COLUMN verification_status ENUM('unverified', 'pending', 'verified') NOT NULL DEFAULT 'unverified';
