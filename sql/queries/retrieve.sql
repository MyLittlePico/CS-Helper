-- name: GetExteriorCount :many
SELECT descriptions.exterior  as category ,COUNT(*) AS count
FROM assets
JOIN descriptions 
ON assets.class_id = descriptions.class_id
WHERE descriptions.category = $1
  AND descriptions.quality = $2
  AND descriptions.collection_name = $3
GROUP BY descriptions.exterior;

-- name: GetDistinctCollection :many
SELECT DISTINCT descriptions.collection_name as collection_name
FROM assets JOIN descriptions 
  ON assets.class_id = descriptions.class_id
WHERE descriptions.category = $1 
  AND descriptions.quality = $2;

  
