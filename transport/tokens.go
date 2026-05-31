package transport

import (
	"CapacityApp/ent/apitoken"
	"context"
	"encoding/base64"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type GenerateTokenRequest struct {
	Token    string `json:"token"`
	ClientID string `json:"client_id"`
}

type GenerateTokenResponse struct {
	AccessToken string `json:"access_token"`
	Message     string `json:"message"`
}

func (server *Server) HandleGenerateAccessToken(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var body GenerateTokenRequest
	err := decoder.Decode(&body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	token, err := server.DB.APIToken.Query().Where(apitoken.Token(body.Token)).Only(context.Background())
	if err != nil {
		http.Error(w, "Token not found", http.StatusNotFound)
		return
	}

	if token.ExpiresAt.Before(time.Now()) {
		http.Error(w, "Token has expired", http.StatusUnauthorized)
		return
	}

	baseAccessToken := rand.Int()
	actualAccessToken := base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(baseAccessToken)))

	response := GenerateTokenResponse{
		AccessToken: actualAccessToken,
		Message:     "Access token generated successfully",
	}

	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
