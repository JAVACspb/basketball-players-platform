package apperrors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrors(t *testing.T) {
	assert.Equal(t, "player not found", ErrPlayerNotFound.Error())
	assert.Equal(t, "team with this id not found", ErrTeamNotFound.Error())
	assert.Equal(t, "invalid page size for listing player", ErrInvalidPlayerPageSize.Error())
	assert.Equal(t, "invalid page number for listing player", ErrInvalidPlayerPageNumber.Error())
}

