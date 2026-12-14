package application

import (
	"context"
	"errors"
	"testing"

	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

func TestReviewService_ListForModerationValidatesFiltersAndPagination(t *testing.T) {
	service := NewReviewService(nil, nil)
	invalidGameID := 0

	for _, test := range []struct {
		name   string
		gameID *int
		limit  int
		offset int
	}{
		{name: "non-positive game ID", gameID: &invalidGameID, limit: 20},
		{name: "zero limit", limit: 0},
		{name: "limit too large", limit: maxReviewsLimit + 1},
		{name: "negative offset", limit: 20, offset: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.ListForModeration(context.Background(), test.gameID, test.limit, test.offset)
			var appErr *appErrors.AppError
			if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeValidation {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}
