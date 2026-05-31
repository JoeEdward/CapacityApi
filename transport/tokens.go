package transport

import (
	"CapacityApp/ent/apitoken"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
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
		http.Error(w, fmt.Sprintf("Token not found: %s %s", body.Token, err), http.StatusNotFound)
		return
	}

	if token.ExpiresAt.Before(time.Now()) {
		http.Error(w, "Token has expired", http.StatusUnauthorized)
		return
	}

	baseAccessToken := rand.Int()
	actualAccessToken := base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(baseAccessToken)))

	err = createTokenInRedis(w, server, actualAccessToken)
	if err != nil {
		http.Error(w, "Redis Error", http.StatusInternalServerError)
		return
	}

	response := GenerateTokenResponse{
		AccessToken: actualAccessToken,
		Message:     "Access token generated successfully",
	}

	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func createTokenInRedis(w http.ResponseWriter, server *Server, token string) (err error) {
	key := fmt.Sprintf("token:%s", token)
	redisToken := map[string]interface{}{
		"token":  token,
		"expiry": time.Now().Add(time.Hour * 2),
	}
	jsonData, err := json.Marshal(redisToken)
	if err != nil {
		return
	}

	_, err = server.Redis.Set(context.Background(), key, jsonData, time.Hour*2).Result()

	return
}
