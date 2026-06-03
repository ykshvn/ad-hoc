package fractal

import (
	"math"
	"math/rand"
)

// Четыре символа — индексы [0,1,2,3]
var chars = []byte{'a', 'b', 'c', 'd'}

type Node struct {
	ID    int     `json:"id"`
	Addr  string  `json:"addr"`  // Буквенный адрес: "a", "ab", "abc"
	Index []int   `json:"index"` // Числовой индекс: [0], [0,1], [0,1,2]
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

type Edge struct {
	Source int  `json:"source"`
	Target int  `json:"target"`
	Rank   int  `json:"rank"`
	IsOld  bool `json:"is_old"`
}

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
	Order int    `json:"order"`
	SeedN int    `json:"seed_n"`
}

// indexToAddr преобразует числовой индекс в буквенный адрес
func indexToAddr(index []int) string {
	addr := make([]byte, len(index))
	for i, v := range index {
		if v >= 0 && v < len(chars) {
			addr[i] = chars[v]
		} else {
			addr[i] = '?'
		}
	}
	return string(addr)
}

func GenerateFromNodeCount(nodeCount, seedN int) *Graph {
	if nodeCount < 1 {
		nodeCount = 1
	}
	if seedN < 2 {
		seedN = 2
	}

	order := 1
	total := seedN
	for total < nodeCount {
		order++
		total *= seedN
	}

	full := Generate(seedN, order)

	g := &Graph{
		Nodes: full.Nodes[:nodeCount],
		Edges: make([]Edge, 0),
		Order: order,
		SeedN: seedN,
	}

	for _, e := range full.Edges {
		if e.Source < nodeCount && e.Target < nodeCount {
			g.Edges = append(g.Edges, e)
		}
	}

	return g
}

func Generate(seedN, order int) *Graph {
	totalVertices := 1
	for i := 0; i < order; i++ {
		totalVertices *= seedN
	}

	g := &Graph{
		Nodes: make([]Node, totalVertices),
		Edges: make([]Edge, 0),
		Order: order,
		SeedN: seedN,
	}

	for id := 0; id < totalVertices; id++ {
		index := make([]int, order)
		temp := id
		for i := order - 1; i >= 0; i-- {
			index[i] = temp % seedN
			temp /= seedN
		}
		// НОВОЕ: заполняем буквенный адрес
		g.Nodes[id] = Node{
			ID:    id,
			Index: index,
			Addr:  indexToAddr(index),
		}
	}

	for i := 0; i < totalVertices; i++ {
		for j := i + 1; j < totalVertices; j++ {
			if isConnected(g.Nodes[i].Index, g.Nodes[j].Index) {
				rank := getEdgeRank(g.Nodes[i].Index, g.Nodes[j].Index)
				g.Edges = append(g.Edges, Edge{
					Source: i,
					Target: j,
					Rank:   rank,
					IsOld:  rank < order,
				})
			}
		}
	}

	return g
}

func isConnected(a, b []int) bool {
	n := len(a)
	k := -1
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			k = i
			break
		}
	}
	if k == -1 {
		return false
	}
	for i := k + 1; i < n; i++ {
		if a[i] != b[k] || b[i] != a[k] {
			return false
		}
	}
	return true
}

func getEdgeRank(a, b []int) int {
	L := len(a)
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return L - i
		}
	}
	return -1
}

func ComputeLayout(g *Graph, width, height float64) {
	if len(g.Nodes) == 0 {
		return
	}

	full := Generate(g.SeedN, g.Order)
	computeRecursive(full.Nodes, g.SeedN, g.Order, 0, 0, width, height)

	for i := 0; i < len(g.Nodes); i++ {
		g.Nodes[i].X = full.Nodes[i].X
		g.Nodes[i].Y = full.Nodes[i].Y
	}
}

func computeRecursive(nodes []Node, seedN, order int, offsetX, offsetY, sizeX, sizeY float64) {
	if order < 1 || len(nodes) == 0 {
		return
	}

	nodesPerCopy := len(nodes) / seedN

	anchors := make([][2]float64, seedN)
	centerX := offsetX + sizeX/2
	centerY := offsetY + sizeY/2
	radius := math.Min(sizeX, sizeY) / 2 * 0.8

	for i := 0; i < seedN; i++ {
		angle := 2*math.Pi*float64(i)/float64(seedN) + 5*math.Pi/4
		anchors[i] = [2]float64{
			centerX + radius*math.Cos(angle),
			centerY + radius*math.Sin(angle),
		}
	}

	if order == 1 {
		for i := 0; i < len(nodes); i++ {
			nodes[i].X = anchors[i][0]
			nodes[i].Y = anchors[i][1]
		}
		return
	}

	subSize := math.Min(sizeX, sizeY) * 0.5
	for i := 0; i < seedN; i++ {
		startIdx := i * nodesPerCopy
		endIdx := (i + 1) * nodesPerCopy
		computeRecursive(
			nodes[startIdx:endIdx], seedN, order-1,
			anchors[i][0]-subSize/2, anchors[i][1]-subSize/2,
			subSize, subSize,
		)
	}
}

func GenerateRandomLayout(g *Graph, width, height float64) {
	for i := range g.Nodes {
		g.Nodes[i].X = rand.Float64() * width
		g.Nodes[i].Y = rand.Float64() * height
	}
}
