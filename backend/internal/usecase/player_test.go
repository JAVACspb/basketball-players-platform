package usecase

import (
	"context"
	"testing"

	"backend/api/gen"
	"backend/internal/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPlayerRepo struct {
	mock.Mock
}

func (m *MockPlayerRepo) CreatePlayer(ctx context.Context, player *gen.PlayerCreate) (*gen.Player, error) {
	args := m.Called(ctx, player)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*gen.Player), args.Error(1)
}

func (m *MockPlayerRepo) UpdatePlayer(ctx context.Context, playerID int64, player *gen.PlayerUpdate) (*gen.Player, error) {
	args := m.Called(ctx, playerID, player)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*gen.Player), args.Error(1)
}

func (m *MockPlayerRepo) DeletePlayer(ctx context.Context, playerID int64) error {
	args := m.Called(ctx, playerID)
	return args.Error(0)
}

func (m *MockPlayerRepo) GetPlayer(ctx context.Context, playerID int64) (*gen.Player, error) {
	args := m.Called(ctx, playerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*gen.Player), args.Error(1)
}

func (m *MockPlayerRepo) GetPlayerList(ctx context.Context, pageSize, pageNumber uint64) ([]gen.Player, error) {
	args := m.Called(ctx, pageSize, pageNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]gen.Player), args.Error(1)
}

func TestNewPlayerUsecase(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)
	assert.NotNil(t, uc)
	assert.Equal(t, repo, uc.r)
}

func TestPlayerUC_CreatePlayer(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	playerCreate := &gen.PlayerCreate{
		Name:        "John",
		Surname:     "Doe",
		Age:         25,
		Height:      1900,
		Weight:      85000,
		Citizenship: "USA",
		Role:        "PG",
		TeamId:      1,
	}

	expectedPlayer := &gen.Player{
		Id:          1,
		Name:        "John",
		Surname:     "Doe",
		Age:         25,
		Height:      1900,
		Weight:      85000,
		Citizenship: "USA",
		Role:        gen.PlayerRole("PG"),
		TeamId:      1,
	}

	repo.On("CreatePlayer", ctx, playerCreate).Return(expectedPlayer, nil).Once()

	result, err := uc.CreatePlayer(ctx, playerCreate)

	assert.NoError(t, err)
	assert.Equal(t, expectedPlayer, result)
	repo.AssertExpectations(t)
}

func TestPlayerUC_GetPlayer(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	playerID := int64(1)
	expectedPlayer := &gen.Player{
		Id:          1,
		Name:        "John",
		Surname:     "Doe",
		Age:         25,
		Height:      1900,
		Weight:      85000,
		Citizenship: "USA",
		Role:        gen.PlayerRole("PG"),
		TeamId:      1,
	}

	repo.On("GetPlayer", ctx, playerID).Return(expectedPlayer, nil).Once()

	result, err := uc.GetPlayer(ctx, playerID)

	assert.NoError(t, err)
	assert.Equal(t, expectedPlayer, result)
	repo.AssertExpectations(t)
}

func TestPlayerUC_GetPlayerList(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	expectedPlayers := []gen.Player{
		{
			Id:          1,
			Name:        "John",
			Surname:     "Doe",
			Age:         25,
			Height:      1900,
			Weight:      85000,
			Citizenship: "USA",
			Role:        gen.PlayerRole("PG"),
			TeamId:      1,
		},
	}

	repo.On("GetPlayerList", ctx, uint64(10), uint64(1)).Return(expectedPlayers, nil).Once()

	result, err := uc.GetPlayerList(ctx, 10, 1)

	assert.NoError(t, err)
	assert.Equal(t, expectedPlayers, result)
	repo.AssertExpectations(t)
}

func TestPlayerUC_UpdatePlayer(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	playerID := int64(1)
	playerUpdate := &gen.PlayerUpdate{
		Name: stringPtr("Jane"),
	}

	expectedPlayer := &gen.Player{
		Id:          1,
		Name:        "Jane",
		Surname:     "Doe",
		Age:         25,
		Height:      1900,
		Weight:      85000,
		Citizenship: "USA",
		Role:        gen.PlayerRole("PG"),
		TeamId:      1,
	}

	repo.On("UpdatePlayer", ctx, playerID, playerUpdate).Return(expectedPlayer, nil).Once()

	result, err := uc.UpdatePlayer(ctx, playerID, playerUpdate)

	assert.NoError(t, err)
	assert.Equal(t, expectedPlayer, result)
	repo.AssertExpectations(t)
}

func TestPlayerUC_DeletePlayer(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	playerID := int64(1)

	repo.On("DeletePlayer", ctx, playerID).Return(nil).Once()

	err := uc.DeletePlayer(ctx, playerID)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestPlayerUC_GetPlayer_NotFound(t *testing.T) {
	repo := &MockPlayerRepo{}
	uc := NewPlayerUsecase(repo)

	ctx := context.Background()
	playerID := int64(999)

	repo.On("GetPlayer", ctx, playerID).Return((*gen.Player)(nil), apperrors.ErrPlayerNotFound).Once()

	result, err := uc.GetPlayer(ctx, playerID)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, apperrors.ErrPlayerNotFound, err)
	repo.AssertExpectations(t)
}

func stringPtr(s string) *string {
	return &s
}

