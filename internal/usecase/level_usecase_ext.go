package usecase

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jovan/mybanksoal-api/internal/entity"
	"github.com/jovan/mybanksoal-api/internal/repository"
)

func normalizeAnswerForGrid(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

func compactAutoLayoutQuestions(questions []entity.CrosswordQuestion, width, height int) ([]entity.CrosswordQuestion, error) {
	if len(questions) == 0 {
		return questions, nil
	}

	sort.Slice(questions, func(i, j int) bool {
		li := len(normalizeAnswerForGrid(questions[i].Answer))
		lj := len(normalizeAnswerForGrid(questions[j].Answer))
		if li == lj {
			return questions[i].Number < questions[j].Number
		}
		return li > lj
	})

	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, width)
	}

	placed := make([]*entity.CrosswordQuestion, 0, len(questions))

	fits := func(word string, r, c int, isAcross bool) bool {
		normWord := normalizeAnswerForGrid(word)
		if isAcross {
			if c < 0 || c+len(normWord) > width || r < 0 || r >= height {
				return false
			}
		} else {
			if r < 0 || r+len(normWord) > height || c < 0 || c >= width {
				return false
			}
		}

		for i, char := range normWord {
			cellR, cellC := r, c
			if isAcross {
				cellC += i
			} else {
				cellR += i
			}

			current := grid[cellR][cellC]
			if current != 0 {
				if current != rune(char) {
					return false
				}
			} else if isAcross {
				if (cellR > 0 && grid[cellR-1][cellC] != 0) || (cellR < height-1 && grid[cellR+1][cellC] != 0) {
					return false
				}
			} else {
				if (cellC > 0 && grid[cellR][cellC-1] != 0) || (cellC < width-1 && grid[cellR][cellC+1] != 0) {
					return false
				}
			}
		}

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
		normWord := normalizeAnswerForGrid(q.Answer)
		for i, char := range normWord {
			if isAcross {
				grid[r][c+i] = rune(char)
			} else {
				grid[r+i][c] = rune(char)
			}
		}
		placed = append(placed, q)
	}

	if len(questions) > 0 {
		first := &questions[0]
		place(first, 0, 0, true)
	}

	for i := 1; i < len(questions); i++ {
		q := &questions[i]
		normQ := normalizeAnswerForGrid(q.Answer)
		bestR, bestC, bestIntersections := -1, -1, -1
		bestIsAcross := false
		bestBottom, bestRight := height+1, width+1

		for _, p := range placed {
			normP := normalizeAnswerForGrid(p.Answer)
			for j, charQ := range normQ {
				for k, charP := range normP {
					if charQ != charP {
						continue
					}

					var r, c int
					var isAcross bool
					if p.IsAcross {
						r = p.Row - j
						c = p.Col + k
						isAcross = false
					} else {
						r = p.Row + k
						c = p.Col - j
						isAcross = true
					}

					if !fits(q.Answer, r, c, isAcross) {
						continue
					}

					intersections := 0
					bottom := r
					right := c
					for idx, ch := range normQ {
						cellR, cellC := r, c
						if isAcross {
							cellC += idx
							right = cellC
						} else {
							cellR += idx
							bottom = cellR
						}
						if grid[cellR][cellC] == rune(ch) {
							intersections++
						}
					}

					if intersections > bestIntersections ||
						(intersections == bestIntersections && bottom < bestBottom) ||
						(intersections == bestIntersections && bottom == bestBottom && right < bestRight) ||
						(intersections == bestIntersections && bottom == bestBottom && right == bestRight && (r < bestR || bestR == -1)) ||
						(intersections == bestIntersections && bottom == bestBottom && right == bestRight && r == bestR && (c < bestC || bestC == -1)) {
						bestIntersections = intersections
						bestR = r
						bestC = c
						bestIsAcross = isAcross
						bestBottom = bottom
						bestRight = right
					}
				}
			}
		}

		if bestR == -1 {
			return nil, fmt.Errorf("failed to place '%s': no valid intersection found", q.Answer)
		}
		place(q, bestR, bestC, bestIsAcross)
	}

	minRow, minCol := height, width
	for i := range questions {
		if questions[i].Row < minRow {
			minRow = questions[i].Row
		}
		if questions[i].Col < minCol {
			minCol = questions[i].Col
		}
	}
	for i := range questions {
		questions[i].Row -= minRow
		questions[i].Col -= minCol
	}

	sort.Slice(questions, func(i, j int) bool {
		return questions[i].Number < questions[j].Number
	})

	return questions, nil
}

func (u *levelUseCase) compactLevelLayout(levelID uint) error {
	level, err := u.repo.FindByID(levelID)
	if err != nil {
		return err
	}
	if len(level.Questions) == 0 {
		return nil
	}

	relayout := make([]entity.CrosswordQuestion, len(level.Questions))
	copy(relayout, level.Questions)

	relayout, err = compactAutoLayoutQuestions(relayout, u.crosswordWidth, u.crosswordHeight)
	if err != nil {
		return err
	}

	return u.crosswordQuestionRepo.UpdatePlacements(relayout)
}

func isAutoFillPlacementError(err error) bool {
	return errors.Is(err, repository.ErrCrosswordPlacement) || strings.Contains(err.Error(), "no valid intersection found")
}

func appendAutoFillError(items []map[string]interface{}, level entity.Level, questionID *uint, answer string, err error) []map[string]interface{} {
	item := map[string]interface{}{
		"level_id":   level.ID,
		"level_name": level.Name,
		"error":      err.Error(),
	}
	if questionID != nil {
		item["question_id"] = *questionID
	}
	if answer != "" {
		item["answer"] = answer
	}
	return append(items, item)
}

func (u *levelUseCase) AutoFillLevelsFromQuestionBank() (map[string]interface{}, error) {
	targetQuestionsPerLevel := 25

	usedIDs, err := u.crosswordQuestionRepo.ListUsedQuestionIDs()
	if err != nil {
		return nil, err
	}
	if err := u.questionRepo.UpdateStatuses(usedIDs, entity.StatusPublish); err != nil {
		return nil, err
	}
	used := make(map[uint]struct{}, len(usedIDs))
	for _, id := range usedIDs {
		used[id] = struct{}{}
	}
	usedAnswers := make(map[string]struct{})
	{
		levelOffset := 0
		levelLimit := 100
		for {
			levels, total, err := u.repo.FindAll(levelOffset, levelLimit)
			if err != nil {
				return nil, err
			}
			for _, level := range levels {
				for _, cq := range level.Questions {
					norm := normalizeAnswerForGrid(cq.Answer)
					if norm != "" {
						usedAnswers[norm] = struct{}{}
					}
				}
			}
			levelOffset += levelLimit
			if int64(levelOffset) >= total {
				break
			}
		}
	}

	type candidate struct {
		ID     uint
		Answer string
	}
	var pool []candidate
	totalQuestions := 0
	skippedUsedIDs := 0
	skippedDuplicateAnswers := 0
	skippedEmptyAnswers := 0
	skippedTooLong := 0
	skippedNotPublished := 0
	{
		offset := 0
		limit := 200
		for {
			qs, total, err := u.questionRepo.FindAll(offset, limit)
			if err != nil {
				return nil, err
			}
			for _, q := range qs {
				totalQuestions++
				if q.DeletedAt.Valid {
					continue
				}
				if q.Status == entity.StatusUnpublish {
					skippedNotPublished++
					continue
				}
				if _, ok := used[q.ID]; ok {
					skippedUsedIDs++
					continue
				}
				norm := normalizeAnswerForGrid(q.Answer)
				if norm == "" {
					skippedEmptyAnswers++
					continue
				}
				if len(norm) > u.crosswordWidth && len(norm) > u.crosswordHeight {
					skippedTooLong++
					continue
				}
				if _, ok := usedAnswers[norm]; ok {
					skippedDuplicateAnswers++
					continue
				}
				pool = append(pool, candidate{ID: q.ID, Answer: norm})
				usedAnswers[norm] = struct{}{}
			}
			offset += limit
			if int64(offset) >= total {
				break
			}
		}
	}

	levelsProcessed := 0
	levelsUpdated := 0
	createdCount := 0
	skippedCount := 0
	newlyUsedIDs := make([]uint, 0)
	errorItems := make([]map[string]interface{}, 0)

	levelOffset := 0
	levelLimit := 100
	for {
		levels, total, err := u.repo.FindAll(levelOffset, levelLimit)
		if err != nil {
			return nil, err
		}
		if len(levels) == 0 {
			break
		}
		for _, level := range levels {
			levelsProcessed++
			if len(pool) == 0 {
				break
			}

			working := make([]entity.CrosswordQuestion, len(level.Questions))
			copy(working, level.Questions)

			originalByID := make(map[uint]entity.CrosswordQuestion, len(level.Questions))
			for _, cq := range level.Questions {
				originalByID[cq.ID] = cq
			}

			needsPlacementUpdate := false
			if len(working) > 0 {
				relayout, err := compactAutoLayoutQuestions(working, u.crosswordWidth, u.crosswordHeight)
				if err != nil {
					if isAutoFillPlacementError(err) {
						errorItems = appendAutoFillError(errorItems, level, nil, "", err)
						continue
					} else {
						return nil, err
					}
				}
				working = relayout
				for _, cq := range working {
					if original, ok := originalByID[cq.ID]; ok {
						if original.Row != cq.Row || original.Col != cq.Col || original.IsAcross != cq.IsAcross || original.Number != cq.Number {
							needsPlacementUpdate = true
							break
						}
					}
				}
			}

			maxNumber := 0
			for _, cq := range level.Questions {
				if cq.Number > maxNumber {
					maxNumber = cq.Number
				}
				if cq.QuestionsID != nil {
					used[*cq.QuestionsID] = struct{}{}
				}
			}
			nextNumber := maxNumber + 1

			addedForLevel := 0
			needForLevel := targetQuestionsPerLevel - len(level.Questions)
			if needForLevel < 0 {
				needForLevel = 0
			}
			for addedForLevel < needForLevel && len(pool) > 0 {
				placedOne := false
				for i := 0; i < len(pool) && addedForLevel < needForLevel; {
					c := pool[i]
					if _, ok := used[c.ID]; ok {
						pool[i] = pool[len(pool)-1]
						pool = pool[:len(pool)-1]
						continue
					}

					qid := c.ID
					tentative := make([]entity.CrosswordQuestion, len(working)+1)
					copy(tentative, working)
					tentative[len(working)] = entity.CrosswordQuestion{
						LevelID:     level.ID,
						Number:      nextNumber,
						Answer:      c.Answer,
						QuestionsID: &qid,
					}

					layout, err := compactAutoLayoutQuestions(tentative, u.crosswordWidth, u.crosswordHeight)
					if err != nil {
						if isAutoFillPlacementError(err) {
							skippedCount++
							errorItems = appendAutoFillError(errorItems, level, &c.ID, c.Answer, err)
							i++
							continue
						}
						return nil, err
					}

					var placed entity.CrosswordQuestion
					found := false
					for _, q := range layout {
						if q.Number == nextNumber {
							placed = q
							found = true
							break
						}
					}
					if !found {
						return nil, fmt.Errorf("autofill: missing placed question number %d", nextNumber)
					}

					cq := &entity.CrosswordQuestion{
						LevelID:     level.ID,
						Number:      nextNumber,
						IsAcross:    placed.IsAcross,
						Row:         placed.Row,
						Col:         placed.Col,
						QuestionsID: &qid,
					}
					if err := u.crosswordQuestionRepo.Create(cq); err != nil {
						if isAutoFillPlacementError(err) {
							skippedCount++
							errorItems = appendAutoFillError(errorItems, level, &c.ID, c.Answer, err)
							i++
							continue
						}
						return nil, err
					}

					for idx := range layout {
						if layout[idx].Number == nextNumber {
							layout[idx].ID = cq.ID
							layout[idx].LevelID = level.ID
							layout[idx].QuestionsID = &qid
							layout[idx].Answer = c.Answer
							break
						}
					}

					working = layout
					needsPlacementUpdate = true
					used[c.ID] = struct{}{}
					newlyUsedIDs = append(newlyUsedIDs, c.ID)
					createdCount++
					addedForLevel++
					nextNumber++
					placedOne = true

					pool[i] = pool[len(pool)-1]
					pool = pool[:len(pool)-1]
					continue
				}

				if !placedOne {
					break
				}
			}

			if needsPlacementUpdate && len(working) > 0 {
				if err := u.crosswordQuestionRepo.UpdatePlacements(working); err != nil {
					return nil, err
				}
			}

			if addedForLevel > 0 {
				levelsUpdated++
			}
		}
		levelOffset += levelLimit
		if int64(levelOffset) >= total || len(pool) == 0 {
			break
		}
	}
	if err := u.questionRepo.UpdateStatuses(newlyUsedIDs, entity.StatusPublish); err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"total_questions":           totalQuestions,
		"eligible_questions":        len(pool) + createdCount,
		"skipped_used_question_ids": skippedUsedIDs,
		"skipped_duplicate_answers": skippedDuplicateAnswers,
		"skipped_empty_answers":     skippedEmptyAnswers,
		"skipped_too_long":          skippedTooLong,
		"skipped_not_published":     skippedNotPublished,
		"levels_processed":          levelsProcessed,
		"levels_updated":            levelsUpdated,
		"created":                   createdCount,
		"skipped_unplaceable":       skippedCount,
		"statuses_updated":          len(usedIDs) + len(newlyUsedIDs),
		"remaining_unused":          len(pool),
		"errors":                    errorItems,
	}
	return result, nil
}
func (u *levelUseCase) SubmitLevel(userID, levelID uint, answers map[int]string) (*entity.UserLevelScore, error) {
	level, err := u.repo.FindByID(levelID)
	if err != nil {
		return nil, err
	}

	score := 0
	for _, q := range level.Questions {
		userAns, ok := answers[q.Number]
		if ok && strings.EqualFold(strings.TrimSpace(userAns), q.Answer) {
			score += 10 // 10 points per correct answer
		}
	}

	// Check if user already has a score
	existingScore, err := u.repo.FindScore(userID, levelID)
	if err != nil {
		return nil, err
	}

	if existingScore != nil {
		// Update only if new score is higher
		if score > existingScore.Score {
			existingScore.Score = score
			if err := u.repo.SaveScore(existingScore); err != nil {
				return nil, err
			}
		}
		return existingScore, nil
	}

	// Create new score
	newScore := &entity.UserLevelScore{
		UserID:  userID,
		LevelID: levelID,
		Score:   score,
	}

	if err := u.repo.SaveScore(newScore); err != nil {
		return nil, err
	}

	return newScore, nil
}

func (u *levelUseCase) GetLeaderboard(offset, limit int) ([]repository.LeaderboardEntry, int64, error) {
	return u.repo.GetLeaderboard(offset, limit)
}
