CREATE TABLE profile_languages (
    profile_user_id  BIGINT UNSIGNED NOT NULL,
    language_id      SMALLINT UNSIGNED NOT NULL,
    PRIMARY KEY (profile_user_id, language_id),
    KEY idx_profile_languages_language (language_id),
    CONSTRAINT fk_profile_languages_profile  FOREIGN KEY (profile_user_id) REFERENCES profiles (user_id) ON DELETE CASCADE,
    CONSTRAINT fk_profile_languages_language FOREIGN KEY (language_id)     REFERENCES languages (id)      ON DELETE RESTRICT
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
