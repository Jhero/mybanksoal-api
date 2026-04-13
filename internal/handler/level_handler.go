package handler

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"strings"

	"github.com/jovan/mybanksoal-api/config"
	"github.com/jovan/mybanksoal-api/internal/entity"
	"github.com/jovan/mybanksoal-api/internal/usecase"
	"github.com/jovan/mybanksoal-api/pkg/response"
	"github.com/labstack/echo/v4"
)

type LevelHandler struct {
	useCase          usecase.LevelUseCase
	crosswordWidth   int
	crosswordHeight  int
}

func NewLevelHandler(u usecase.LevelUseCase, cfg *config.Config) *LevelHandler {
	return &LevelHandler{
		useCase:         u,
		crosswordWidth:  cfg.Crossword.Width,
		crosswordHeight: cfg.Crossword.Height,
	}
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

func autoLayoutQuestions(questions []entity.CrosswordQuestion, width, height int) ([]entity.CrosswordQuestion, error) {
	fmt.Printf("AutoLayout called with %d questions\n", len(questions))

	// 1. Sort questions by length (descending) to place longer words first
	sort.Slice(questions, func(i, j int) bool {
		return len(questions[i].Answer) > len(questions[j].Answer)
	})

	// Helper to normalize answer (uppercase, no spaces)
	normalize := func(s string) string {
		return strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	}

	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
	}

	placed := make([]*entity.CrosswordQuestion, 0)

	// Helper: fits checks if word fits at (r, c) with direction (isAcross)
	fits := func(word string, r, c int, isAcross bool) bool {
		normWord := normalize(word)
		// Boundary check
		if isAcross {
			if c < 0 || c+len(normWord) > width {
				return false
			}
			if r < 0 || r >= height {
				return false
			}
		} else {
			if r < 0 || r+len(normWord) > height {
				return false
			}
			if c < 0 || c >= width {
				return false
			}
		}

		// Check each cell
		for i, char := range normWord {
			var cellR, cellC int
			if isAcross {
				cellR, cellC = r, c+i
			} else {
				cellR, cellC = r+i, c
			}

			currentCell := grid[cellR][cellC]
			if currentCell != 0 {
				// Collision check: must match char
				if currentCell != rune(char) {
					return false
				}
			} else {
				// Empty cell check: check neighbors for unintended adjacency
				if isAcross {
					if (cellR > 0 && grid[cellR-1][cellC] != 0) || (cellR < height-1 && grid[cellR+1][cellC] != 0) {
						return false
					}
				} else {
					if (cellC > 0 && grid[cellR][cellC-1] != 0) || (cellC < width-1 && grid[cellR][cellC+1] != 0) {
						return false
					}
				}
			}
		}

		// Check ends (before first char and after last char)
		if isAcross {
			if c > 0 && grid[r][c-1] != 0 {
				return false
			}
			if c+len(normWord) < width && grid[r][c+len(normWord)] != 0 {
				return false
			}
		} else {
			if r > 0 && grid[r-1][c] != 0 {
				return false
			}
			if r+len(normWord) < height && grid[r+len(normWord)][c] != 0 {
				return false
			}
		}

		return true
	}

	place := func(q *entity.CrosswordQuestion, r, c int, isAcross bool) {
		q.Row = r
		q.Col = c
		q.IsAcross = isAcross
		normWord := normalize(q.Answer)
		fmt.Printf("Placing '%s' at (%d, %d) Across:%v\n", normWord, r, c, isAcross)
		for i, char := range normWord {
			if isAcross {
				grid[r][c+i] = rune(char)
			} else {
				grid[r+i][c] = rune(char)
			}
		}
		placed = append(placed, q)
	}

	// Place first word at center
	if len(questions) > 0 {
		first := &questions[0]
		normFirst := normalize(first.Answer)
		r := height / 2
		c := (width - len(normFirst)) / 2
		if c < 0 {
			c = 0
		}
		place(first, r, c, true)
	}

	// Try to place remaining words
	for i := 1; i < len(questions); i++ {
		q := &questions[i]
		normQ := normalize(q.Answer)
		bestScore := -1
		bestR, bestC, bestIsAcross := -1, -1, false

		// Try intersecting with placed words
		for _, p := range placed {
			normP := normalize(p.Answer)
			// Check intersection between q (candidate) and p (placed)
			for j, charQ := range normQ {
				for k, charP := range normP {
					if charQ == charP {
						// Potential intersection at p's k-th char
						// If p is Across, q must be Down
						var r, c int
						var isAcross bool

						if p.IsAcross {
							// p is at (p.Row, p.Col). Intersection is (p.Row, p.Col+k).
							// q (Down) needs its j-th char at this intersection.
							// So q starts at (p.Row-j, p.Col+k).
							r = p.Row - j
							c = p.Col + k
							isAcross = false
						} else {
							// p is Down at (p.Row, p.Col). Intersection is (p.Row+k, p.Col).
							// q (Across) needs its j-th char at this intersection.
							// So q starts at (p.Row+k, p.Col-j).
							r = p.Row + k
							c = p.Col - j
							isAcross = true
						}

						if fits(q.Answer, r, c, isAcross) {
							// Score this position
							score := 1
							if score > bestScore {
								bestScore = score
								bestR, bestC, bestIsAcross = r, c, isAcross
							}
						}
					}
				}
			}
		}

		if bestR != -1 {
			place(q, bestR, bestC, bestIsAcross)
		} else {
			// Failed to place with intersection.
			// Since we require intersection for valid crossword, this is an error.
			return nil, fmt.Errorf("failed to place '%s': no valid intersection found", q.Answer)
		}
	}

	return questions, nil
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
		var err error
		questions, err = autoLayoutQuestions(questions, h.crosswordWidth, h.crosswordHeight)
		if err != nil {
			return response.Error(c, http.StatusBadRequest, fmt.Sprintf("Auto-layout failed for level '%s'", l.Title), err.Error())
		}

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
