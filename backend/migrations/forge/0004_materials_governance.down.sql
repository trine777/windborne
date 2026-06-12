DELETE FROM materials WHERE source = 'seed' AND external_id IN
  ('qs-notes-distillation','qs-presentation-narrative',
   'qs-expense-reporting-caliber','qs-internal-forge-calibration');

ALTER TABLE materials
  DROP COLUMN ip_grade,
  DROP COLUMN category;
