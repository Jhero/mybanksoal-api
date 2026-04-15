ALTER TABLE questions MODIFY status VARCHAR(20) DEFAULT 'publish';

UPDATE questions
SET status = 'publish'
WHERE status = 'draft' OR status IS NULL OR status = '';
