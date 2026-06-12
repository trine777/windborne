DROP TABLE IF EXISTS material_requests;

ALTER TABLE materials
  DROP COLUMN IF EXISTS origin_request_id,
  DROP COLUMN IF EXISTS distilled_from,
  DROP COLUMN IF EXISTS origin,
  DROP COLUMN IF EXISTS review_status;
