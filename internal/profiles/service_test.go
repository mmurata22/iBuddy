package profiles

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// UpdateMyProfile validates before ever touching the repository or cache,
// so a nil repo/cache is safe here - if the validation short-circuit ever
// regressed, this would panic instead of failing cleanly.

func TestUpdateMyProfile_RejectsEmptyDisplayName(t *testing.T) {
	svc := NewService(nil, nil)

	_, err := svc.UpdateMyProfile(context.Background(), UpdateInput{UserID: 1, DisplayName: "   "})

	assert.ErrorIs(t, err, ErrInvalidDisplayName)
}
