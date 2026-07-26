CREATE TABLE itinerary_stops (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    itinerary_id  BIGINT UNSIGNED NOT NULL,
    name          VARCHAR(150) NOT NULL,
    description   TEXT,
    order_index   SMALLINT UNSIGNED NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_itinerary_stops_order (itinerary_id, order_index),
    CONSTRAINT fk_itinerary_stops_itinerary FOREIGN KEY (itinerary_id) REFERENCES itineraries (id) ON DELETE CASCADE
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
