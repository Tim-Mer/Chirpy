package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Tim-Mer/Chirpy/internal/auth"
	"github.com/Tim-Mer/Chirpy/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type chirp_input struct {
	Body    string    `json:"body"`
	User_id uuid.UUID `json:"user_id"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func dbToLocalChirp(input database.Chirp) Chirp {
	return Chirp{
		ID:        input.ID,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
		Body:      input.Body,
		UserID:    input.UserID,
	}
}

func handlerHealthz(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	writer.Write([]byte("OK"))
}

func validateChirp(c_chirp chirp_input) (bool, string, string) {
	if len(c_chirp.Body) > 140 {
		return false, "", ""
	}
	return true, c_chirp.Body, removeProfanity(c_chirp.Body)
}

func (cfg *apiConfig) createChirp(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	c_chirp := chirp_input{}
	err := decoder.Decode(&c_chirp)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	valid, _, clean_body := validateChirp(c_chirp)
	if !valid {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp sent")
		return
	}
	db_chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   clean_body,
		UserID: c_chirp.User_id,
	})
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, dbToLocalChirp(db_chirp))
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type respError struct {
		Error string `json:"error"`
	}
	respBody := respError{
		Error: msg,
	}
	respondWithJSON(w, code, respBody)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}

func removeProfanity(s string) string {
	profanity := []string{"kerfuffle", "sharbert", "fornax"}
	spl := strings.Split(s, " ")
	for i, t := range spl {
		if slices.Contains(profanity, strings.ToLower(t)) {
			spl[i] = "****"
		}
	}
	return strings.Join(spl, " ")
}

func (cfg *apiConfig) createAPIUser(w http.ResponseWriter, r *http.Request) {
	email, password, err := getParamsFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error getting email address from input")
		return
	} else {
		hashed_password, err := auth.HashPassword(password)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		db_user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
			Email:          email,
			HashedPassword: hashed_password,
		})
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		c_user := User{
			ID:        uuid.UUID(db_user.ID),
			CreatedAt: db_user.CreatedAt,
			UpdatedAt: db_user.UpdatedAt,
			Email:     db_user.Email,
		}
		respondWithJSON(w, http.StatusCreated, c_user)
	}
}

func getParamsFromRequest(r *http.Request) (string, string, error) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		return "", "", err
	}
	return params.Email, params.Password, nil
}

func (cfg *apiConfig) getChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	val := make([]Chirp, len(chirps))
	for i, chirp := range chirps {
		val[i] = dbToLocalChirp(chirp)
	}
	respondWithJSON(w, http.StatusOK, val)
}

func (cfg *apiConfig) getSingleChirp(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")
	chirpUUID, err := uuid.Parse(chirpID)
	if err != nil { // Didn't send a valid uuid
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	chirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpUUID)
	if err != nil { // Chirp not found on the database
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, dbToLocalChirp(chirp))
}

func (cfg *apiConfig) login(w http.ResponseWriter, r *http.Request) {
	in_email, in_password, err := getParamsFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	db_user, err := cfg.dbQueries.GetUser(r.Context(), in_email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	valid, err := auth.CheckPasswordHash(in_password, db_user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !valid {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	respondWithJSON(w, http.StatusOK, User{
		ID:        db_user.ID,
		CreatedAt: db_user.CreatedAt,
		UpdatedAt: db_user.UpdatedAt,
		Email:     db_user.Email,
	})
}
