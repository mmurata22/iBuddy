CREATE TABLE itineraries (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    local_id      BIGINT UNSIGNED NOT NULL,
    title         VARCHAR(150) NOT NULL,
    description   TEXT,
    city          VARCHAR(100) NOT NULL,
    is_published  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_itineraries_local (local_id),
    KEY idx_itineraries_city_published (city, is_published),
    CONSTRAINT fk_itineraries_local FOREIGN KEY (local_id) REFERENCES users (id) ON DELETE CASCADE
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
