package repo

/*
import (
	"context"
	"errors"
	"testing"

	"backend/api/gen"
	"backend/internal/apperrors"
	"backend/pkg/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPool struct {
	mock.Mock
}

type MockRow struct {
	mock.Mock
	id int64
}

func (m *MockRow) Scan(dest ...interface{}) error {
	args := m.Called(dest)
	if len(dest) > 0 {
		if id, ok := dest[0].(*int64); ok {
			*id = m.id
		}
	}
	return args.Error(0)
}

type MockExecResult struct {
	rowsAffected int64
}

func (m *MockExecResult) RowsAffected() int64 {
	return m.rowsAffected
}

func (m *MockExecResult) Insert() bool {
	return false
}

func (m *MockExecResult) Update() bool {
	return false
}

func (m *MockExecResult) Delete() bool {
	return false
}

func (m *MockExecResult) Select() bool {
	return false
}

func (m *MockExecResult) String() string {
	return ""
}

func (m *MockPool) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	var callArgs []interface{}
	callArgs = append(callArgs, ctx, sql)
	callArgs = append(callArgs, args...)
	mockArgs := m.Called(callArgs...)
	if mockArgs.Get(0) == nil {
		return nil
	}
	row := mockArgs.Get(0).(*MockRow)
	if len(mockArgs) > 1 {
		if id, ok := mockArgs.Get(1).(int64); ok {
			row.id = id
		}
	}
	return row
}

func (m *MockPool) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	var callArgs []interface{}
	callArgs = append(callArgs, ctx, sql)
	callArgs = append(callArgs, args...)
	mockArgs := m.Called(callArgs...)
	rowsAffected := int64(0)
	if mockArgs.Get(0) != nil {
		if result, ok := mockArgs.Get(0).(*MockExecResult); ok {
			rowsAffected = result.rowsAffected
		}
	}
	cmdTag := pgconn.NewCommandTag("")
	if rowsAffected > 0 {
		cmdTag = pgconn.NewCommandTag("DELETE 1")
	}
	return cmdTag, mockArgs.Error(1)
}

func (m *MockPool) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	var callArgs []interface{}
	callArgs = append(callArgs, ctx, sql)
	callArgs = append(callArgs, args...)
	mockArgs := m.Called(callArgs...)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(*MockRows), mockArgs.Error(1)
}

type MockRows struct {
	mock.Mock
	rows []gen.Player
	idx  int
}

func (m *MockRows) Next() bool {
	if m.idx < len(m.rows) {
		m.idx++
		return true
	}
	return false
}

func (m *MockRows) Scan(dest ...interface{}) error {
	args := m.Called(dest)
	if args.Error(0) != nil {
		return args.Error(0)
	}
	if m.idx > 0 && m.idx <= len(m.rows) {
		player := m.rows[m.idx-1]
		if len(dest) >= 9 {
			if id, ok := dest[0].(*int64); ok {
				*id = player.Id
			}
			if name, ok := dest[1].(*string); ok {
				*name = player.Name
			}
			if surname, ok := dest[2].(*string); ok {
				*surname = player.Surname
			}
			if age, ok := dest[3].(*int); ok {
				*age = int(player.Age)
			}
			if height, ok := dest[4].(*int); ok {
				*height = int(player.Height)
			}
			if weight, ok := dest[5].(*int); ok {
				*weight = int(player.Weight)
			}
			if citizenship, ok := dest[6].(*string); ok {
				*citizenship = player.Citizenship
			}
			if role, ok := dest[7].(*gen.PlayerRole); ok {
				*role = player.Role
			}
			if teamId, ok := dest[8].(*int64); ok {
				*teamId = player.TeamId
			}
		}
	}
	return nil
}

func (m *MockRows) Close() {
	m.Called()
}

func (m *MockRows) Err() error {
	return nil
}

func (m *MockRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag("")
}

func (m *MockRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (m *MockRows) Values() ([]interface{}, error) {
	return nil, nil
}

func (m *MockRows) RawValues() [][]byte {
	return nil
}

func (m *MockRows) Conn() *pgx.Conn {
	return nil
}

func TestNewPlayerRepo(t *testing.T) {
	pg := &postgres.Postgres{}
	repo := NewPlayerRepo(pg)
	assert.NotNil(t, repo)
	assert.Equal(t, pg, repo.pg)
}

func TestPlayerRepo_getPool(t *testing.T) {
	pg := &postgres.Postgres{}
	repo := NewPlayerRepo(pg)
	pool := repo.getPool()
	assert.Equal(t, pg.Pool, pool)

	mockPool := &MockPool{}
	repoWithPool := NewPlayerRepoWithPool(pg, mockPool)
	pool2 := repoWithPool.getPool()
	assert.Equal(t, mockPool, pool2)
}

func TestPlayerRepo_CreatePlayer(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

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

	mockRow := &MockRow{id: 1}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(mockRow, int64(1)).Once()
	mockRow.On("Scan", mock.Anything).Return(nil).Once()

	player, err := repo.CreatePlayer(ctx, playerCreate)

	assert.NoError(t, err)
	assert.NotNil(t, player)
	assert.Equal(t, int64(1), player.Id)
	assert.Equal(t, playerCreate.Name, player.Name)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_CreatePlayer_Error(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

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

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Return(errors.New("database error")).Once()

	player, err := repo.CreatePlayer(ctx, playerCreate)

	assert.Error(t, err)
	assert.Nil(t, player)
	assert.Contains(t, err.Error(), "repo.CreatePlayer")
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayer_NotFound(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(999)

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Return(pgx.ErrNoRows).Once()

	player, err := repo.GetPlayer(ctx, playerID)

	assert.Error(t, err)
	assert.Nil(t, player)
	assert.Equal(t, apperrors.ErrPlayerNotFound, err)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayer_Error(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(1)

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Return(errors.New("database error")).Once()

	player, err := repo.GetPlayer(ctx, playerID)

	assert.Error(t, err)
	assert.Nil(t, player)
	assert.Contains(t, err.Error(), "repo.GetPlayer")
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayerList(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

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

	mockRows := &MockRows{rows: expectedPlayers}
	mockRows.On("Scan", mock.Anything).Return(nil).Once()
	mockRows.On("Close").Return().Once()
	mockPool.On("Query", ctx, mock.Anything, mock.Anything, mock.Anything).Return(mockRows, nil).Once()

	players, err := repo.GetPlayerList(ctx, 10, 1)

	assert.NoError(t, err)
	assert.Len(t, players, 1)
	assert.Equal(t, expectedPlayers[0], players[0])
	mockPool.AssertExpectations(t)
	mockRows.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayerList_QueryError(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()

	mockPool.On("Query", ctx, mock.Anything, mock.Anything, mock.Anything).Return((*MockRows)(nil), errors.New("database error")).Once()

	players, err := repo.GetPlayerList(ctx, 10, 1)

	assert.Error(t, err)
	assert.Nil(t, players)
	assert.Contains(t, err.Error(), "repo.GetPlayerList")
	mockPool.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayerList_ScanError(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()

	mockRows := &MockRows{rows: []gen.Player{{Id: 1}}}
	mockRows.On("Scan", mock.Anything).Return(errors.New("scan error")).Once()
	mockRows.On("Close").Return().Once()
	mockPool.On("Query", ctx, mock.Anything, mock.Anything, mock.Anything).Return(mockRows, nil).Once()

	players, err := repo.GetPlayerList(ctx, 10, 1)

	assert.Error(t, err)
	assert.Nil(t, players)
	assert.Contains(t, err.Error(), "repo.GetPlayerList")
	mockPool.AssertExpectations(t)
	mockRows.AssertExpectations(t)
}

func TestPlayerRepo_UpdatePlayer(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(1)
	playerUpdate := &gen.PlayerUpdate{
		Name: stringPtr("Updated"),
	}

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Run(func(args mock.Arguments) {
		dest := args.Get(0).([]interface{})
		if id, ok := dest[0].(*int64); ok {
			*id = 1
		}
		if name, ok := dest[1].(*string); ok {
			*name = "Updated"
		}
		if surname, ok := dest[2].(*string); ok {
			*surname = "Doe"
		}
		if age, ok := dest[3].(*int); ok {
			*age = 25
		}
		if height, ok := dest[4].(*int); ok {
			*height = 1900
		}
		if weight, ok := dest[5].(*int); ok {
			*weight = 85000
		}
		if citizenship, ok := dest[6].(*string); ok {
			*citizenship = "USA"
		}
		if role, ok := dest[7].(*gen.PlayerRole); ok {
			*role = gen.PlayerRole("PG")
		}
		if teamId, ok := dest[8].(*int64); ok {
			*teamId = 1
		}
	}).Return(nil).Once()

	player, err := repo.UpdatePlayer(ctx, playerID, playerUpdate)

	assert.NoError(t, err)
	assert.NotNil(t, player)
	assert.Equal(t, "Updated", player.Name)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_UpdatePlayer_NotFound(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(999)
	playerUpdate := &gen.PlayerUpdate{
		Name: stringPtr("Updated"),
	}

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Return(pgx.ErrNoRows).Once()

	player, err := repo.UpdatePlayer(ctx, playerID, playerUpdate)

	assert.Error(t, err)
	assert.Nil(t, player)
	assert.Equal(t, apperrors.ErrPlayerNotFound, err)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_UpdatePlayer_Error(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(1)
	playerUpdate := &gen.PlayerUpdate{
		Name: stringPtr("Updated"),
	}

	mockRow := &MockRow{}
	mockPool.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(mockRow, nil).Once()
	mockRow.On("Scan", mock.Anything).Return(errors.New("database error")).Once()

	player, err := repo.UpdatePlayer(ctx, playerID, playerUpdate)

	assert.Error(t, err)
	assert.Nil(t, player)
	assert.Contains(t, err.Error(), "repo.UpdatePlayer")
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestPlayerRepo_DeletePlayer(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(1)

	mockResult := &MockExecResult{rowsAffected: 1}
	mockPool.On("Exec", ctx, mock.Anything, playerID).Return(mockResult, nil).Once()

	err := repo.DeletePlayer(ctx, playerID)

	assert.NoError(t, err)
	mockPool.AssertExpectations(t)
}

func TestPlayerRepo_DeletePlayer_NotFound(t *testing.T) {
	pg := &postgres.Postgres{}
	mockPool := &MockPool{}
	repo := NewPlayerRepoWithPool(pg, mockPool)

	ctx := context.Background()
	playerID := int64(999)

	mockResult := &MockExecResult{rowsAffected: 0}
	mockPool.On("Exec", ctx, mock.Anything, playerID).Return(mockResult, nil).Once()

	err := repo.DeletePlayer(ctx, playerID)

	assert.Error(t, err)
	assert.Equal(t, apperrors.ErrPlayerNotFound, err)
	mockPool.AssertExpectations(t)
}

func TestPlayerRepo_GetPlayerList_InvalidPageNumber(t *testing.T) {
	pg := &postgres.Postgres{}
	repo := NewPlayerRepo(pg)

	ctx := context.Background()
	result, err := repo.GetPlayerList(ctx, 10, 0)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, apperrors.ErrInvalidPlayerPageNumber, err)
}

func TestPlayerRepo_GetPlayerList_InvalidPageSize(t *testing.T) {
	pg := &postgres.Postgres{}
	repo := NewPlayerRepo(pg)

	ctx := context.Background()
	result, err := repo.GetPlayerList(ctx, 0, 1)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, apperrors.ErrInvalidPlayerPageSize, err)
}

func stringPtr(s string) *string {
	return &s
}

*/
