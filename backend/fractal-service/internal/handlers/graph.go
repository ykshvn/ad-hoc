package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/ykshvn/ad-hoc/fractal-service/internal/fractal"
)

type GenerateRequest struct {
	NodeCount int `json:"node_count"`
	SeedN     int `json:"seed_n"`
}

func GenerateGraph(w http.ResponseWriter, r *http.Request) {
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	fmt.Println(req)

	g := fractal.GenerateFromNodeCount(req.NodeCount, req.SeedN)
	fractal.GenerateRandomLayout(g, 1000, 800)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
}

func GetNormalizedGraph(w http.ResponseWriter, r *http.Request) {
	nodeCount, _ := strconv.Atoi(r.URL.Query().Get("node_count"))
	seedN, _ := strconv.Atoi(r.URL.Query().Get("seed_n"))
	if seedN < 2 {
		seedN = 4
	}

	g := fractal.GenerateFromNodeCount(nodeCount, seedN)
	fractal.ComputeLayout(g, 1000, 800)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
}
