CREATE TABLE languages (
    id    SMALLINT UNSIGNED NOT NULL AUTO_INCREMENT,
    code  VARCHAR(10) NOT NULL,
    name  VARCHAR(50) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_languages_code (code)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
