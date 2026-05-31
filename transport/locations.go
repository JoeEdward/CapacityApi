package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (server *Server) GetLocation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	locationId, err := strconv.Atoi(vars["location"])

	if err != nil {
		http.Error(w, "Invalid location ID format", http.StatusBadRequest)
		return
	}

	location, err := server.DB.Location.Get(context.Background(), locationId)

	if err != nil {
		http.Error(w, "Location not found", http.StatusNotFound)
		return
	}

	err = json.NewEncoder(w).Encode(location)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
