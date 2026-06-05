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
}

func GenerateGraph(w http.ResponseWriter, r *http.Request) {
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.NodeCount < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad amount of nodes"}`))
	}

	g := fractal.Generate(req.NodeCount)
	fractal.GenerateRandomLayout(g, 1000, 800)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
}

func GetNormalizedGraph(w http.ResponseWriter, r *http.Request) {
	nodeCount, _ := strconv.Atoi(r.URL.Query().Get("node_count"))
	if nodeCount < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad amount of nodes"}`))
	}

	// g := fractal.Generate(nodeCount)
	// for i := range g.Nodes {
	// 	fmt.Printf("%v - %v\n", g.Nodes[i].Index, g.Nodes[i].Addr)
	// }

	g := fractal.ComputeLayout(nodeCount, 1000, 800)
	for i := range g.Nodes {
		fmt.Println(g.Nodes[i])
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
}
