-- levels: add deleted_at
ALTER TABLE levels ADD COLUMN deleted_at TIMESTAMP NULL DEFAULT NULL AFTER updated_at;
CREATE INDEX idx_levels_deleted_at ON levels(deleted_at);

-- user_level_scores: add deleted_at
ALTER TABLE user_level_scores ADD COLUMN deleted_at TIMESTAMP NULL DEFAULT NULL AFTER updated_at;
CREATE INDEX idx_user_level_scores_deleted_at ON user_level_scores(deleted_at);

-- crossword_questions: add created_at, updated_at, deleted_at
ALTER TABLE crossword_questions ADD COLUMN created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE crossword_questions ADD COLUMN updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;
ALTER TABLE crossword_questions ADD COLUMN deleted_at TIMESTAMP NULL DEFAULT NULL;
CREATE INDEX idx_crossword_questions_deleted_at ON crossword_questions(deleted_at);
