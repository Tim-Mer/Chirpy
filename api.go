package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func handlerHealthz(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	writer.Write([]byte("OK"))
}

func validateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
	} else {
		if len(params.Body) > 140 {
			respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		} else {
			type returnVals struct {
				Valid        bool   `json:"valid"`
				Body         string `json:"body"`
				Cleaned_body string `json:"cleaned_body"`
			}
			retVal := returnVals{
				Valid:        true,
				Body:         params.Body,
				Cleaned_body: removeProfanity(params.Body),
			}
			respondWithJSON(w, http.StatusOK, retVal)
		}
	}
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
	email, err := getEmailFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error getting email address from input")
		return
	} else {
		db_user, err := cfg.dbQueries.CreateUser(r.Context(), email)
		c_user := User{
			ID:        uuid.UUID(db_user.ID),
			CreatedAt: db_user.CreatedAt,
			UpdatedAt: db_user.UpdatedAt,
			Email:     db_user.Email,
		}
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondWithJSON(w, http.StatusCreated, c_user)
		fmt.Println(email)
	}
}

func getEmailFromRequest(r *http.Request) (string, error) {
	type parameters struct {
		Email string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		return "", err
	}
	return params.Email, nil
}
