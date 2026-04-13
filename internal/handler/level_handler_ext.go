package handler

import (
	"net/http"
	"strconv"

	"github.com/jovan/mybanksoal-api/pkg/response"
	"github.com/labstack/echo/v4"
)

type SubmitLevelRequest struct {
	Answers map[int]string `json:"answers"`
}

func (h *LevelHandler) SubmitLevel(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "Invalid ID", "")
	}

	var req SubmitLevelRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error(), "")
	}

	// Get user ID from context (set by middleware)
	userID := c.Get("user_id").(uint)

	score, err := h.useCase.SubmitLevel(userID, uint(id), req.Answers)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.Success(c, http.StatusOK, "Level submitted successfully", score)
}

func (h *LevelHandler) GetLeaderboard(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	leaderboard, total, err := h.useCase.GetLeaderboard(offset, limit)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, err.Error(), "")
	}

	return response.SuccessWithPagination(c, http.StatusOK, "Leaderboard fetched successfully", leaderboard, page, limit, total)
}

func (h *LevelHandler) AutoFillLevels(c echo.Context) error {
	result, err := h.useCase.AutoFillLevelsFromQuestionBank()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Failed to auto-fill levels", err.Error())
	}
	return response.Success(c, http.StatusOK, "Levels auto-filled successfully", result)
}
