-- +goose Up
CREATE TABLE properties(
    asset_id BIGINT PRIMARY KEY,
    float_value REAL NOT NULL,
    FOREIGN KEY (asset_id) REFERENCES assets(asset_id) ON DELETE CASCADE 
);

-- +goose Down
DROP TABLE properties;

