package handler

import (
	"net/http"
	"strconv"

	"github.com/jovan/mybanksoal-api/internal/entity"
	"github.com/jovan/mybanksoal-api/internal/usecase"
	"github.com/jovan/mybanksoal-api/pkg/response"
	"github.com/labstack/echo/v4"
)

type LevelHandler struct {
	useCase usecase.LevelUseCase
}

func NewLevelHandler(u usecase.LevelUseCase) *LevelHandler {
	return &LevelHandler{u}
}

// GetLevels returns all levels with their crosswords
func (h *LevelHandler) GetLevels(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	levels, total, err := h.useCase.GetLevels(offset, limit)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}
	return response.SuccessWithPagination(c, http.StatusOK, "Levels fetched successfully", levels, page, limit, total)
}

func (h *LevelHandler) GetLevel(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid ID", "")
	}

	level, err := h.useCase.GetLevelByID(uint(id))
	if err != nil {
		return response.Error(c, http.StatusNotFound, "Level not found", "")
	}

	return response.Success(c, http.StatusOK, "Level fetched successfully", level)
}

type CreateLevelRequest struct {
	Name string `json:"name" validate:"required"`
}

func (h *LevelHandler) CreateLevel(c echo.Context) error {
	var req CreateLevelRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error(), "")
	}
	if err := c.Validate(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error(), "")
	}

	level, err := h.useCase.CreateLevel(req.Name)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.Success(c, http.StatusCreated, "Level created successfully", level)
}

type UpdateLevelRequest struct {
	Name string `json:"name"`
}

func (h *LevelHandler) UpdateLevel(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid ID", "")
	}

	var req UpdateLevelRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error(), "")
	}

	level, err := h.useCase.UpdateLevel(uint(id), req.Name)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.Success(c, http.StatusOK, "Level updated successfully", level)
}

func (h *LevelHandler) DeleteLevel(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid ID", "")
	}

	if err := h.useCase.DeleteLevel(uint(id)); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.Success(c, http.StatusOK, "Level deleted successfully", nil)
}

type ImportQuestion struct {
	Number   int    `json:"number"`
	Clue     string `json:"clue"`
	Answer   string `json:"answer"`
	IsAcross bool   `json:"isAcross"`
	Row      int    `json:"row"`
	Col      int    `json:"col"`
}

type ImportLevelItem struct {
	ID        int              `json:"id"`
	Title     string           `json:"title"`
	Questions []ImportQuestion `json:"questions"`
}

type ImportLevelsRequest struct {
	Levels []ImportLevelItem `json:"levels"`
}

func autoLayoutQuestions(questions []entity.CrosswordQuestion, width, height int) []entity.CrosswordQuestion {
	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
	}
	fitsAcross := func(answer string, r, c int) bool {
		if c+len(answer) > width {
			return false
		}
		for i := 0; i < len(answer); i++ {
			ch := rune(answer[i])
			cell := grid[r][c+i]
			if cell != 0 && cell != ch {
				return false
			}
		}
		return true
	}
	placeAcross := func(answer string, r, c int) {
		for i := 0; i < len(answer); i++ {
			grid[r][c+i] = rune(answer[i])
		}
	}
	fitsDown := func(answer string, r, c int) bool {
		if r+len(answer) > height {
			return false
		}
		for i := 0; i < len(answer); i++ {
			ch := rune(answer[i])
			cell := grid[r+i][c]
			if cell != 0 && cell != ch {
				return false
			}
		}
		return true
	}
	placeDown := func(answer string, r, c int) {
		for i := 0; i < len(answer); i++ {
			grid[r+i][c] = rune(answer[i])
		}
	}
	for idx := range questions {
		q := &questions[idx]
		if q.Row > 0 || q.Col > 0 {
			continue
		}
		ans := q.Answer
		if q.IsAcross {
			placed := false
			for r := 0; r < height && !placed; r++ {
				for c := 0; c < width && !placed; c++ {
					if fitsAcross(ans, r, c) {
						placeAcross(ans, r, c)
						q.Row = r
						q.Col = c
						placed = true
					}
				}
			}
			if !placed {
				q.Row = 0
				q.Col = 0
			}
		} else {
			placed := false
			for r := 0; r < height && !placed; r++ {
				for c := 0; c < width && !placed; c++ {
					if fitsDown(ans, r, c) {
						placeDown(ans, r, c)
						q.Row = r
						q.Col = c
						placed = true
					}
				}
			}
			if !placed {
				q.Row = 0
				q.Col = 0
			}
		}
	}
	return questions
}

func (h *LevelHandler) ImportLevels(c echo.Context) error {
	var req ImportLevelsRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error(), "")
	}

	var levels []entity.Level
	for _, l := range req.Levels {
		var questions []entity.CrosswordQuestion
		for _, q := range l.Questions {
			questions = append(questions, entity.CrosswordQuestion{
				Number:   q.Number,
				Clue:     q.Clue,
				Answer:   q.Answer,
				IsAcross: q.IsAcross,
				Row:      q.Row,
				Col:      q.Col,
			})
		}
		questions = autoLayoutQuestions(questions, 15, 15)

		level := entity.Level{
			Name:      l.Title,
			Questions: questions,
		}
		levels = append(levels, level)
	}

	if err := h.useCase.BulkCreateLevels(levels); err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.Success(c, http.StatusCreated, "Levels imported successfully", nil)
}
