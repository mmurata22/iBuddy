CREATE TABLE matches (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    traveler_id  BIGINT UNSIGNED NOT NULL,
    local_id     BIGINT UNSIGNED NOT NULL,
    status       ENUM('pending', 'accepted', 'declined', 'cancelled') NOT NULL DEFAULT 'pending',
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_matches_traveler_local (traveler_id, local_id),
    KEY idx_matches_local (local_id),
    CONSTRAINT fk_matches_traveler FOREIGN KEY (traveler_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_matches_local    FOREIGN KEY (local_id)    REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT chk_matches_distinct_users CHECK (traveler_id <> local_id)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
