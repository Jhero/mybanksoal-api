package repository

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jovan/mybanksoal-api/config"
	"github.com/jovan/mybanksoal-api/internal/entity"
	"gorm.io/gorm"
)

var ErrCrosswordPlacement = errors.New("invalid crossword placement")

type CrosswordQuestionRepository interface {
	Create(question *entity.CrosswordQuestion) error
	FindAll(levelID uint, offset, limit int) ([]entity.CrosswordQuestion, int64, error)
	FindByID(id uint) (*entity.CrosswordQuestion, error)
	Update(question *entity.CrosswordQuestion) error
	Delete(id uint) error
	ListUsedQuestionIDs() ([]uint, error)
	UpdatePlacements(questions []entity.CrosswordQuestion) error
}

type crosswordQuestionRepository struct {
	db     *gorm.DB
	width  int
	height int
}

func NewCrosswordQuestionRepository(db *gorm.DB, cfg *config.Config) CrosswordQuestionRepository {
	return &crosswordQuestionRepository{
		db:     db,
		width:  cfg.Crossword.Width,
		height: cfg.Crossword.Height,
	}
}

type crosswordCell struct {
	Row int
	Col int
}

type crosswordCellInfo struct {
	Char      rune
	HasAcross bool
	HasDown   bool
}

func normalizeCrosswordAnswer(s string) string {
	return strings.ToUpper(strings.ReplaceAll(s, " ", ""))
}

func wordCells(answer string, row, col int, isAcross bool) []crosswordCell {
	norm := normalizeCrosswordAnswer(answer)
	cells := make([]crosswordCell, 0, len(norm))
	for i := range norm {
		if isAcross {
			cells = append(cells, crosswordCell{Row: row, Col: col + i})
		} else {
			cells = append(cells, crosswordCell{Row: row + i, Col: col})
		}
	}
	return cells
}

func (r *crosswordQuestionRepository) autoPlace(candidate *entity.CrosswordQuestion, existing []entity.CrosswordQuestion, width, height int) error {
	normCandidate := normalizeCrosswordAnswer(candidate.Answer)
	if normCandidate == "" {
		return fmt.Errorf("%w: answer cannot be empty", ErrCrosswordPlacement)
	}

	if len(existing) == 0 {
		row := height / 2
		col := (width - len(normCandidate)) / 2
		if col < 0 {
			col = 0
		}
		candidate.Row = row
		candidate.Col = col
		candidate.IsAcross = true
		return nil
	}

	for _, p := range existing {
		normP := normalizeCrosswordAnswer(p.Answer)
		if normP == "" {
			continue
		}

		for j, charQ := range normCandidate {
			for k, charP := range normP {
				if charQ != charP {
					continue
				}

				tmp := *candidate
				if p.IsAcross {
					tmp.IsAcross = false
					tmp.Row = p.Row - j
					tmp.Col = p.Col + k
				} else {
					tmp.IsAcross = true
					tmp.Row = p.Row + k
					tmp.Col = p.Col - j
				}

				if err := r.validatePlacement(&tmp, existing, width, height); err == nil {
					candidate.Row = tmp.Row
					candidate.Col = tmp.Col
					candidate.IsAcross = tmp.IsAcross
					return nil
				}
			}
		}
	}

	return fmt.Errorf("%w: failed to place '%s': no valid intersection found", ErrCrosswordPlacement, candidate.Answer)
}

func (r *crosswordQuestionRepository) validatePlacement(candidate *entity.CrosswordQuestion, existing []entity.CrosswordQuestion, width, height int) error {
	normCandidate := normalizeCrosswordAnswer(candidate.Answer)
	if normCandidate == "" {
		return fmt.Errorf("%w: answer cannot be empty", ErrCrosswordPlacement)
	}
	if candidate.Row < 0 || candidate.Col < 0 {
		return fmt.Errorf("%w: row/col must be >= 0", ErrCrosswordPlacement)
	}
	if candidate.Row >= height || candidate.Col >= width {
		return fmt.Errorf("%w: row/col out of bounds", ErrCrosswordPlacement)
	}
	if candidate.IsAcross {
		if candidate.Col+len(normCandidate) > width {
			return fmt.Errorf("%w: word '%s' out of bounds", ErrCrosswordPlacement, candidate.Answer)
		}
	} else {
		if candidate.Row+len(normCandidate) > height {
			return fmt.Errorf("%w: word '%s' out of bounds", ErrCrosswordPlacement, candidate.Answer)
		}
	}

	grid := make(map[crosswordCell]crosswordCellInfo, 256)

	for _, q := range existing {
		norm := normalizeCrosswordAnswer(q.Answer)
		if norm == "" {
			continue
		}

		cells := wordCells(q.Answer, q.Row, q.Col, q.IsAcross)
		for i, cell := range cells {
			if cell.Row < 0 || cell.Col < 0 || cell.Row >= height || cell.Col >= width {
				return fmt.Errorf("%w: existing crossword data out of bounds", ErrCrosswordPlacement)
			}

			ch := rune(norm[i])
			info, ok := grid[cell]
			if ok && info.Char != ch {
				return fmt.Errorf("%w: existing crossword data has collision at (%d,%d)", ErrCrosswordPlacement, cell.Row, cell.Col)
			}
			info.Char = ch
			if q.IsAcross {
				info.HasAcross = true
			} else {
				info.HasDown = true
			}
			grid[cell] = info
		}
	}

	intersectionCount := 0
	candidateCells := wordCells(candidate.Answer, candidate.Row, candidate.Col, candidate.IsAcross)
	for i, cell := range candidateCells {
		ch := rune(normCandidate[i])
		if info, ok := grid[cell]; ok {
			if info.Char != ch {
				return fmt.Errorf("%w: word '%s' collides at (%d,%d)", ErrCrosswordPlacement, candidate.Answer, cell.Row, cell.Col)
			}
			if candidate.IsAcross {
				if info.HasAcross {
					return fmt.Errorf("%w: word '%s' overlaps an across word at (%d,%d)", ErrCrosswordPlacement, candidate.Answer, cell.Row, cell.Col)
				}
				if info.HasDown {
					intersectionCount++
				}
			} else {
				if info.HasDown {
					return fmt.Errorf("%w: word '%s' overlaps a down word at (%d,%d)", ErrCrosswordPlacement, candidate.Answer, cell.Row, cell.Col)
				}
				if info.HasAcross {
					intersectionCount++
				}
			}
		}
	}

	if len(existing) > 0 && intersectionCount == 0 {
		return fmt.Errorf("%w: word '%s' has no intersection with existing words", ErrCrosswordPlacement, candidate.Answer)
	}

	return nil
}

func (r *crosswordQuestionRepository) Create(question *entity.CrosswordQuestion) error {
	if question.QuestionsID != nil {
		var q entity.Question
		if err := r.db.First(&q, *question.QuestionsID).Error; err != nil {
			return err
		}
		question.Clue = q.Content
		question.Answer = q.Answer
	}

	var existing []entity.CrosswordQuestion
	if err := r.db.Where("level_id = ?", question.LevelID).Find(&existing).Error; err != nil {
		return err
	}
	if question.Row < 0 || question.Col < 0 {
		if err := r.autoPlace(question, existing, r.width, r.height); err != nil {
			return err
		}
	}
	if err := r.validatePlacement(question, existing, r.width, r.height); err != nil {
		return err
	}
	return r.db.Create(question).Error
}

func (r *crosswordQuestionRepository) FindAll(levelID uint, offset, limit int) ([]entity.CrosswordQuestion, int64, error) {
	var questions []entity.CrosswordQuestion
	var total int64
	query := r.db.Model(&entity.CrosswordQuestion{})
	if levelID != 0 {
		query = query.Where("level_id = ?", levelID)
	}
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Offset(offset).Limit(limit).Find(&questions).Error
	return questions, total, err
}

func (r *crosswordQuestionRepository) FindByID(id uint) (*entity.CrosswordQuestion, error) {
	var question entity.CrosswordQuestion
	err := r.db.First(&question, id).Error
	if err != nil {
		return nil, err
	}
	return &question, nil
}

func (r *crosswordQuestionRepository) Update(question *entity.CrosswordQuestion) error {
	var existing []entity.CrosswordQuestion
	if err := r.db.Where("level_id = ? AND id <> ?", question.LevelID, question.ID).Find(&existing).Error; err != nil {
		return err
	}
	if question.Row < 0 || question.Col < 0 {
		if err := r.autoPlace(question, existing, r.width, r.height); err != nil {
			return err
		}
	}
	if err := r.validatePlacement(question, existing, r.width, r.height); err != nil {
		return err
	}
	return r.db.Save(question).Error
}

func (r *crosswordQuestionRepository) Delete(id uint) error {
	return r.db.Delete(&entity.CrosswordQuestion{}, id).Error
}

func (r *crosswordQuestionRepository) ListUsedQuestionIDs() ([]uint, error) {
	var ids []uint
	err := r.db.Model(&entity.CrosswordQuestion{}).
		Where("questions_id IS NOT NULL").
		Distinct("questions_id").
		Pluck("questions_id", &ids).Error
	return ids, err
}

func (r *crosswordQuestionRepository) UpdatePlacements(questions []entity.CrosswordQuestion) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, q := range questions {
			if err := tx.Model(&entity.CrosswordQuestion{}).
				Where("id = ?", q.ID).
				Updates(map[string]interface{}{
					"number":    q.Number,
					"is_across": q.IsAcross,
					"row":       q.Row,
					"col":       q.Col,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
