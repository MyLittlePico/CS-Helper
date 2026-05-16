-- name: InsertAssets :exec
INSERT INTO  assets (
    asset_id,
    class_id, 
    instance_id, 
    steam_id, 
    in_storage
)
VALUES(
    unnest(@asset_ids::BIGINT[]),  
    unnest(@class_ids::BIGINT[]),
    unnest(@instance_ids::BIGINT[]),
    unnest(@steam_ids::BIGINT[]), 
    unnest(@in_storages::BOOLEAN[]) 
)
ON CONFLICT (asset_id)
DO NOTHING;


-- name: InsertDescriptions :exec
INSERT INTO descriptions (
    class_id,
    item_name,
    collection_name, 
    category,
    quality, 
    exterior
)
VALUES (
    unnest(@class_ids::BIGINT[]),  
    unnest(@item_names::TEXT[]), 
    unnest(@collection_names::TEXT[]),
    unnest(@categories::t_category[]),
    unnest(@qualities::t_quality[]),
    unnest(@exteriors::t_exterior[])
)
ON CONFLICT (class_id)
DO NOTHING;

-- name: InsertProperties :exec
INSERT INTO properties (asset_id, float_value)
VALUES (
    unnest(@asset_ids::BIGINT[]),  
    unnest(@float_values::REAL[])
)
ON CONFLICT (asset_id)
DO NOTHING;

