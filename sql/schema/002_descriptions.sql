-- +goose Up
CREATE TYPE t_category AS ENUM ('Normal', 'StatTrak™');
CREATE TYPE t_exterior AS ENUM('Factory New', 'Minimal Wear', 'Field-Tested', 'Well-Worn', 'Battle-Scarred');
CREATE TYPE t_quality AS ENUM('Consumer Grade', 'Industrial Grade', 'Mil-Spec Grade', 'Restricted', 'Classified', 'Covert');


CREATE TABLE descriptions(
    class_id BIGINT PRIMARY KEY,
    item_name TEXT NOT NULL,
    collection_name TEXT NOT NULL,
    category t_category,
    quality t_quality,
    exterior  t_exterior
);

-- +goose Down
DROP TABLE descriptions;
DROP TYPE t_category;
DROP TYPE t_exterior;
DROP TYPE t_quality;

