-- +goose Up
CREATE TABLE assets(
    asset_id BIGINT PRIMARY KEY,
    class_id BIGINT NOT NULL,
    instance_id BIGINT NOT NULL,
    steam_id BIGINT NOT NULL,
    in_storage BOOLEAN NOT NULL
);

-- +goose Down
DROP TABLE assets;

