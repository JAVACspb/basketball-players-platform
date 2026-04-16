package v1

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/api/gen"
	"backend/internal/apperrors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/oapi-codegen/nethttp-middleware"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupTestServer(mockUC *MockPlayer) *httptest.Server {
	serversImpl := NewPlayersServerImpl(mockUC)

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	swagger, err := gen.GetSwagger()
	if err != nil {
		panic("Error loading swagger spec: " + err.Error())
	}
	swagger.Servers = nil

	r.Use(nethttpmiddleware.OapiRequestValidator(swagger))

	server := gen.NewStrictHandler(serversImpl, []gen.StrictMiddlewareFunc{})
	gen.HandlerFromMux(server, r)

	return httptest.NewServer(r)
}

func TestCreatePlayer(t *testing.T) {
	mockUC := &MockPlayer{}
	server := setupTestServer(mockUC)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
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

		mockUC.On("CreatePlayer", mock.Anything, playerCreate).Return(expectedPlayer, nil).Once()

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusCreated, resp.StatusCode)

		var response gen.Player
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		require.Equal(t, *expectedPlayer, response)

		mockUC.AssertExpectations(t)
	})

	t.Run("team not found", func(t *testing.T) {
		playerCreate := &gen.PlayerCreate{
			Name:        "Jane",
			Surname:     "Smith",
			Age:         30,
			Height:      1800,
			Weight:      75000,
			Citizenship: "CAN",
			Role:        "C",
			TeamId:      999,
		}

		mockUC.On("CreatePlayer", mock.Anything, playerCreate).Return((*gen.Player)(nil), apperrors.ErrTeamNotFound).Once()

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("invalid name too long", func(t *testing.T) {
		playerCreate := &gen.PlayerCreate{
			Name:        string(make([]byte, 51)),
			Surname:     "Doe",
			Age:         25,
			Height:      1900,
			Weight:      85000,
			Citizenship: "USA",
			Role:        "PG",
			TeamId:      1,
		}

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid age too low", func(t *testing.T) {
		playerCreate := &gen.PlayerCreate{
			Name:        "John",
			Surname:     "Doe",
			Age:         10,
			Height:      1900,
			Weight:      85000,
			Citizenship: "USA",
			Role:        "PG",
			TeamId:      1,
		}

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid role", func(t *testing.T) {
		playerCreate := &gen.PlayerCreate{
			Name:        "John",
			Surname:     "Doe",
			Age:         25,
			Height:      1900,
			Weight:      85000,
			Citizenship: "USA",
			Role:        "INVALID",
			TeamId:      1,
		}

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("create with database error", func(t *testing.T) {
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

		mockUC.On("CreatePlayer", mock.Anything, playerCreate).Return((*gen.Player)(nil), errors.New("database error")).Once()

		body, _ := json.Marshal(playerCreate)
		resp, err := http.Post(server.URL+"/players", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})
}

func TestGetPlayer(t *testing.T) {
	mockUC := &MockPlayer{}
	server := setupTestServer(mockUC)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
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

		mockUC.On("GetPlayer", mock.Anything, playerID).Return(expectedPlayer, nil).Once()

		resp, err := http.Get(server.URL + "/players/1")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var response gen.Player
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		require.Equal(t, *expectedPlayer, response)

		mockUC.AssertExpectations(t)
	})

	t.Run("player not found", func(t *testing.T) {
		playerID := int64(999)

		mockUC.On("GetPlayer", mock.Anything, playerID).Return((*gen.Player)(nil), apperrors.ErrPlayerNotFound).Once()

		resp, err := http.Get(server.URL + "/players/999")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNotFound, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("invalid id format", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/players/abc")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("get player with error", func(t *testing.T) {
		playerID := int64(1)

		mockUC.On("GetPlayer", mock.Anything, playerID).Return((*gen.Player)(nil), errors.New("database error")).Once()

		resp, err := http.Get(server.URL + "/players/1")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})
}

func TestListPlayers(t *testing.T) {
	mockUC := &MockPlayer{}
	server := setupTestServer(mockUC)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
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
			{
				Id:          2,
				Name:        "Jane",
				Surname:     "Smith",
				Age:         30,
				Height:      1800,
				Weight:      75000,
				Citizenship: "CAN",
				Role:        gen.PlayerRole("C"),
				TeamId:      2,
			},
		}

		mockUC.On("GetPlayerList", mock.Anything, uint64(20), uint64(1)).Return(expectedPlayers, nil).Once()

		resp, err := http.Get(server.URL + "/players?page_size=20&page_number=1")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var response []gen.Player
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		require.Equal(t, expectedPlayers, response)

		mockUC.AssertExpectations(t)
	})

	t.Run("page size too large", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/players?page_size=101&page_number=1")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestUpdatePlayer(t *testing.T) {
	mockUC := &MockPlayer{}
	server := setupTestServer(mockUC)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
		playerID := int64(1)
		playerUpdate := &gen.PlayerUpdate{
			Name:        stringPtr("John"),
			Surname:     stringPtr("Doe"),
			Age:         intPtr(26),
			Height:      intPtr(1910),
			Weight:      intPtr(86000),
			Citizenship: stringPtr("USA"),
			Role:        playerUpdateRolePtr(gen.PlayerUpdateRole("PG")),
			TeamId:      int64Ptr(1),
		}

		expectedPlayer := &gen.Player{
			Id:          1,
			Name:        "John",
			Surname:     "Doe",
			Age:         26,
			Height:      1910,
			Weight:      86000,
			Citizenship: "USA",
			Role:        gen.PlayerRole("PG"),
			TeamId:      1,
		}

		mockUC.On("UpdatePlayer", mock.Anything, playerID, playerUpdate).Return(expectedPlayer, nil).Once()

		body, _ := json.Marshal(playerUpdate)
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/players/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var response gen.Player
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		require.Equal(t, *expectedPlayer, response)

		mockUC.AssertExpectations(t)
	})

	t.Run("player not found", func(t *testing.T) {
		playerID := int64(999)
		playerUpdate := &gen.PlayerUpdate{
			Name: stringPtr("Jane"),
		}

		mockUC.On("UpdatePlayer", mock.Anything, playerID, playerUpdate).Return((*gen.Player)(nil), apperrors.ErrPlayerNotFound).Once()

		body, _ := json.Marshal(playerUpdate)
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/players/999", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNotFound, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("team not found", func(t *testing.T) {
		playerID := int64(1)
		playerUpdate := &gen.PlayerUpdate{
			TeamId: int64Ptr(999),
		}

		mockUC.On("UpdatePlayer", mock.Anything, playerID, playerUpdate).Return((*gen.Player)(nil), apperrors.ErrTeamNotFound).Once()

		body, _ := json.Marshal(playerUpdate)
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/players/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("update with partial fields", func(t *testing.T) {
		playerID := int64(1)
		playerUpdate := &gen.PlayerUpdate{
			Name: stringPtr("Updated"),
		}

		expectedPlayer := &gen.Player{
			Id:          1,
			Name:        "Updated",
			Surname:     "Doe",
			Age:         25,
			Height:      1900,
			Weight:      85000,
			Citizenship: "USA",
			Role:        gen.PlayerRole("PG"),
			TeamId:      1,
		}

		mockUC.On("UpdatePlayer", mock.Anything, playerID, playerUpdate).Return(expectedPlayer, nil).Once()

		body, _ := json.Marshal(playerUpdate)
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/players/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var response gen.Player
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		require.Equal(t, *expectedPlayer, response)

		mockUC.AssertExpectations(t)
	})

	t.Run("update with error", func(t *testing.T) {
		playerID := int64(1)
		playerUpdate := &gen.PlayerUpdate{
			Name: stringPtr("Updated"),
		}

		mockUC.On("UpdatePlayer", mock.Anything, playerID, playerUpdate).Return((*gen.Player)(nil), errors.New("database error")).Once()

		body, _ := json.Marshal(playerUpdate)
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/players/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})
}

func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func int64Ptr(i int64) *int64 {
	return &i
}

func playerUpdateRolePtr(r gen.PlayerUpdateRole) *gen.PlayerUpdateRole {
	return &r
}

func TestDeletePlayer(t *testing.T) {
	mockUC := &MockPlayer{}
	server := setupTestServer(mockUC)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
		playerID := int64(1)

		mockUC.On("DeletePlayer", mock.Anything, playerID).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/players/1", nil)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNoContent, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("player not found", func(t *testing.T) {
		playerID := int64(999)

		mockUC.On("DeletePlayer", mock.Anything, playerID).Return(apperrors.ErrPlayerNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/players/999", nil)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNotFound, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})

	t.Run("invalid id format", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/players/xyz", nil)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("delete with error", func(t *testing.T) {
		playerID := int64(999)

		mockUC.On("DeletePlayer", mock.Anything, playerID).Return(errors.New("database error")).Once()

		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/players/999", nil)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		mockUC.AssertExpectations(t)
	})
}
