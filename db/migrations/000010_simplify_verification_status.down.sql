ALTER TABLE users MODIFY COLUMN verification_status ENUM('unverified', 'pending', 'verified', 'rejected') NOT NULL DEFAULT 'unverified';
