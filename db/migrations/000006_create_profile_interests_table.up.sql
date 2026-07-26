CREATE TABLE profile_interests (
    profile_user_id  BIGINT UNSIGNED NOT NULL,
    interest_id      SMALLINT UNSIGNED NOT NULL,
    PRIMARY KEY (profile_user_id, interest_id),
    KEY idx_profile_interests_interest (interest_id),
    CONSTRAINT fk_profile_interests_profile  FOREIGN KEY (profile_user_id) REFERENCES profiles (user_id) ON DELETE CASCADE,
    CONSTRAINT fk_profile_interests_interest FOREIGN KEY (interest_id)     REFERENCES interests (id)      ON DELETE RESTRICT
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
