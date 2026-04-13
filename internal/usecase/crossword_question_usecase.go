package usecase

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jovan/mybanksoal-api/internal/entity"
	"github.com/jovan/mybanksoal-api/internal/repository"
)

var ErrCrosswordPlacement = errors.New("invalid crossword placement")

type CrosswordQuestionUseCase interface {
	CreateQuestion(question *entity.CrosswordQuestion) error
	GetQuestions(levelID uint, offset, limit int) ([]entity.CrosswordQuestion, int64, error)
	GetQuestion(id uint) (*entity.CrosswordQuestion, error)
	UpdateQuestion(id uint, updates map[string]interface{}) (*entity.CrosswordQuestion, error)
	DeleteQuestion(id uint) error
}

type crosswordQuestionUseCase struct {
	repo repository.CrosswordQuestionRepository
}

func NewCrosswordQuestionUseCase(repo repository.CrosswordQuestionRepository) CrosswordQuestionUseCase {
	return &crosswordQuestionUseCase{repo}
}

func (u *crosswordQuestionUseCase) CreateQuestion(question *entity.CrosswordQuestion) error {
	if err := u.repo.Create(question); err != nil {
		if errors.Is(err, repository.ErrCrosswordPlacement) {
			msg := err.Error()
			prefix := repository.ErrCrosswordPlacement.Error() + ": "
			msg = strings.TrimPrefix(msg, prefix)
			return fmt.Errorf("%w: %s", ErrCrosswordPlacement, msg)
		}
		return err
	}
	return nil
}

func (u *crosswordQuestionUseCase) GetQuestions(levelID uint, offset, limit int) ([]entity.CrosswordQuestion, int64, error) {
	return u.repo.FindAll(levelID, offset, limit)
}

func (u *crosswordQuestionUseCase) GetQuestion(id uint) (*entity.CrosswordQuestion, error) {
	return u.repo.FindByID(id)
}

func (u *crosswordQuestionUseCase) UpdateQuestion(id uint, updates map[string]interface{}) (*entity.CrosswordQuestion, error) {
	question, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Simple update logic, in real app might use mapstructure or manual assignment
	if val, ok := updates["number"]; ok {
		question.Number = int(val.(float64))
	}
	if val, ok := updates["clue"]; ok {
		question.Clue = val.(string)
	}
	if val, ok := updates["answer"]; ok {
		question.Answer = val.(string)
	}
	if val, ok := updates["isAcross"]; ok {
		question.IsAcross = val.(bool)
	}
	if val, ok := updates["row"]; ok {
		question.Row = int(val.(float64))
	}
	if val, ok := updates["col"]; ok {
		question.Col = int(val.(float64))
	}
	if val, ok := updates["questions_id"]; ok {
		if val == nil {
			question.QuestionsID = nil
		} else {
			qid := uint(val.(float64))
			question.QuestionsID = &qid
		}
	}
	if val, ok := updates["level_id"]; ok {
		question.LevelID = uint(val.(float64))
	}

	if err := u.repo.Update(question); err != nil {
		if errors.Is(err, repository.ErrCrosswordPlacement) {
			msg := err.Error()
			prefix := repository.ErrCrosswordPlacement.Error() + ": "
			msg = strings.TrimPrefix(msg, prefix)
			return nil, fmt.Errorf("%w: %s", ErrCrosswordPlacement, msg)
		}
		return nil, err
	}
	return question, nil
}

func (u *crosswordQuestionUseCase) DeleteQuestion(id uint) error {
	return u.repo.Delete(id)
}
