package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync/atomic"
	"time"

	"github.com/axiomaticretroactivity/chirpy-server/internal/auth"
	"github.com/axiomaticretroactivity/chirpy-server/internal/database"
	"github.com/google/uuid"
)

type apiConfig struct {
	dbQueries      *database.Queries
	fileserverHits atomic.Int32
	platform       string
	secret         string
	polkaKey       string
}

type userResponse struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type chirpResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    string    `json:"user_id"`
}

type refreshResponse struct {
	Token string `json:"token"`
}

type contextKey string

const contextKeyUserID contextKey = "userID"

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) middlewareLoggedIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := auth.GetBearerToken(r.Header)
		if err != nil {
			respondWithError(w, 401, "You are not logged in")
			return
		}
		userID, err := auth.ValidateJWT(token, cfg.secret)
		if err != nil {
			respondWithError(w, 401, "You are not logged in")
			return
		}
		ctx := context.WithValue(r.Context(), contextKeyUserID, userID)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write(fmt.Appendf(nil, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load()))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 403, "You do not have permission to reset the users table")
	}
	cfg.fileserverHits.Store(0)
	err := cfg.dbQueries.DeleteAllUsers(r.Context())
	if err != nil {
		respondWithError(w, 500, "Error resetting users table")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Reset success"))
}

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	ctx := r.Context()
	val := ctx.Value(contextKeyUserID)
	userID := val.(uuid.UUID)
	params.UserID = userID

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	cleanedBody := replaceContent(params.Body, "****", profanity)

	chirp, err := cfg.dbQueries.CreateChirp(
		r.Context(),
		database.CreateChirpParams{
			Body:   cleanedBody,
			UserID: params.UserID,
		},
	)
	if err != nil {
		respondWithError(w, 500, "Error creating chirp")
		return
	}

	respondWithJSON(w, 201, formatChirp(chirp))
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	if !isEmail(params.Email) {
		respondWithError(w, 400, "Invalid email for user")
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, "Error creating password")
		return
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		HashedPassword: hashedPassword,
		Email:          params.Email,
	})
	if err != nil {
		respondWithError(w, 500, "Error creating user")
		return
	}

	respBody := userResponse{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, 201, respBody)
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	ctx := r.Context()
	val := ctx.Value(contextKeyUserID)
	userID := val.(uuid.UUID)

	_, err = cfg.dbQueries.GetUserByID(r.Context(), userID)
	if err != nil {
		respondWithError(w, 500, "Failed to retrieve user info")
	}

	if !isEmail(params.Email) {
		respondWithError(w, 400, "Invalid email for user")
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, "Error creating password")
		return
	}

	user, err := cfg.dbQueries.UpdateUserInfo(
		r.Context(),
		database.UpdateUserInfoParams{
			ID:             userID,
			Email:          params.Email,
			HashedPassword: hashedPassword,
		})

	if err != nil {
		respondWithError(w, 500, "Error updating user")
		return
	}

	respBody := userResponse{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, 200, respBody)
}

func (cfg *apiConfig) handlerUpgradeUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}

	key, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, "Missing or malformed authorization header")
		return
	}
	if key != cfg.polkaKey {
		respondWithError(w, 401, "Invalid API key")
		return
	}

	userID, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, 400, "Invalid user ID provided")
		return
	}

	_, err = cfg.dbQueries.UpgradeUser(r.Context(), userID)
	if err != nil {
		respondWithError(w, 404, "User not found")
		return
	}

	w.WriteHeader(204)
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	user, err := cfg.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	correctPassword, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !correctPassword || err != nil {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	defaultLoggedInSeconds := 3600 // seconds, or one hour
	accessTokenExpiresIn := time.Duration(defaultLoggedInSeconds) * time.Second
	token, err := auth.MakeJWT(user.ID, cfg.secret, accessTokenExpiresIn)
	if err != nil {
		respondWithError(w, 500, "Failed to provide access token")
		return
	}

	defaultRefreshTokenLife := 1440 // hours, or sixty days
	refreshTokenExpiresIn := time.Duration(defaultRefreshTokenLife) * time.Hour
	refreshTokenString, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, 500, "Failed to provide refresh token")
		return
	}
	refreshToken, err := cfg.dbQueries.CreateRefreshToken(
		r.Context(),
		database.CreateRefreshTokenParams{
			Token:     refreshTokenString,
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(refreshTokenExpiresIn),
			RevokedAt: sql.NullTime{Valid: false},
		})

	respBody := userResponse{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken.Token,
		IsChirpyRed:  user.IsChirpyRed,
	}
	respondWithJSON(w, 200, respBody)
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Bad auth header")
		return
	}

	refreshToken, err := cfg.dbQueries.GetRefreshToken(r.Context(), token)
	if err != nil || time.Now().After(refreshToken.ExpiresAt) || refreshToken.RevokedAt.Valid {
		respondWithError(w, 401, "You are not logged in")
		return
	}

	userID, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), refreshToken.Token)
	if err != nil {
		respondWithError(w, 404, "User not found")
		return
	}

	defaultTokenLife := 3600 // seconds, or one hour
	accessTokenExpiresIn := time.Duration(defaultTokenLife) * time.Second
	accessToken, err := auth.MakeJWT(userID, cfg.secret, accessTokenExpiresIn)
	if err != nil {
		respondWithError(w, 500, "Failed to provide token")
		return
	}

	respBody := refreshResponse{
		Token: accessToken,
	}

	respondWithJSON(w, 200, respBody)
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "You are not logged in")
		return
	}

	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, 404, "No token found to revoke")
		return
	}

	w.WriteHeader(204)
}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.dbQueries.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, 500, "Failed to get chirps")
		return
	}

	var chirpsSlice []chirpResponse
	authorIDString := r.URL.Query().Get("author_id")
	authorID, err := uuid.Parse(authorIDString)
	if err != nil {
		authorID = uuid.Nil
	}

	if authorID == uuid.Nil {
		for _, chirp := range chirps {
			chirpsSlice = append(chirpsSlice, formatChirp(chirp))
		}
	} else {
		for _, chirp := range chirps {
			if chirp.UserID == authorID {
				chirpsSlice = append(chirpsSlice, formatChirp(chirp))
			}
		}
	}

	if r.URL.Query().Get("sort") == "desc" {
		sort.Slice(chirpsSlice, func(i int, j int) bool {
			return chirpsSlice[i].CreatedAt.After(chirpsSlice[j].CreatedAt)
		})
	} else {
		sort.Slice(chirpsSlice, func(i int, j int) bool {
			return chirpsSlice[i].CreatedAt.Before(chirpsSlice[j].CreatedAt)
		})
	}

	respondWithJSON(w, 200, chirpsSlice)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("id")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil {
		respondWithError(w, 400, "Invalid chirp ID provided")
		return
	}

	chirp, err := cfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "Chirp not found")
		return
	}

	respBody := chirp
	respondWithJSON(w, 200, respBody)
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("id")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil {
		respondWithError(w, 400, "Invalid chirp ID provided")
		return
	}

	chirp, err := cfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "Chirp not found")
		return
	}

	ctx := r.Context()
	val := ctx.Value(contextKeyUserID)
	userID := val.(uuid.UUID)

	if chirp.UserID != userID {
		respondWithError(w, 403, "You are not the author of this chirp")
		return
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 500, "Failed to delete chirp")
		return
	}

	w.WriteHeader(204)
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type returnVals struct {
		Error string `json:"error"`
	}
	respBody := returnVals{Error: msg}
	respondWithJSON(w, code, respBody)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}
