package fractal

import (
	"math"
	"math/rand"
)

var (
	chars    = []byte{'a', 'b', 'c', 'd'}
	alphabet = map[byte][]byte{
		'a': {'a', 'b', 'd', 'c'},
		'b': {'b', 'd', 'c', 'a'},
		'c': {'c', 'a', 'b', 'd'},
		'd': {'d', 'c', 'a', 'b'},
	}
)

const (
	SEEDN  = 4
	WIDTH  = float64(1000)
	HEIGHT = float64(800)
)

type Node struct {
	ID    int     `json:"id"`
	Addr  string  `json:"addr"`
	Index []int   `json:"index"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

type Edge struct {
	Source int `json:"source"`
	Target int `json:"target"`
	Rank   int `json:"rank"`
}

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
	Order int    `json:"order"`
	SeedN int    `json:"seed_n"`
}

// TODO: add '0' to not full segments
func indexToAddr(index []int) string {
	addr := make([]byte, len(index))
	for i, v := range index {
		if v >= 0 && v < len(chars) {
			addr[i] = chars[v]
		} else {
			addr[i] = '0'
		}
	}
	return string(addr)
}

func Generate(nodeCount int) *Graph {
	order := int(math.Ceil(math.Sqrt(math.Sqrt(float64(nodeCount)))))

	g := &Graph{
		Nodes: make([]Node, nodeCount),
		Edges: make([]Edge, 0),
		Order: order,
		SeedN: SEEDN,
	}

	for id := range nodeCount {
		index := make([]int, order)
		temp := id
		for i := order - 1; i >= 0; i-- {
			index[i] = temp % SEEDN
			temp /= SEEDN
		}
		g.Nodes[id] = Node{
			ID:    id,
			Index: index,
			Addr:  indexToAddr(index),
		}
	}

	for i := range nodeCount {
		for j := i + 1; j < nodeCount; j++ {
			if isConnected(g.Nodes[i], g.Nodes[j]) {
				rank := getEdgeRank(g.Nodes[i].Index, g.Nodes[j].Index)
				g.Edges = append(g.Edges, Edge{
					Source: i,
					Target: j,
					Rank:   rank,
				})
			}
		}
	}

	return g
}

func isConnected(a, b Node) bool {
	n := len(a.Index)
	k := -1

	for i := range n {
		if a.Index[i] != b.Index[i] {
			k = i
			break
		}
	}
	if k == -1 {
		return false
	}
	for i := k + 1; i < n; i++ {
		if a.Index[i] != b.Index[k] || b.Index[i] != a.Index[k] {
			return false
		}
	}
	return true
}

func getEdgeRank(a, b []int) int {
	L := len(a)
	for i := range a {
		if a[i] != b[i] {
			return L - i
		}
	}
	return -1
}

func ComputeLayout(nodeCount int) *Graph {
	order := int(math.Ceil(math.Sqrt(math.Sqrt(float64(nodeCount)))))
	if nodeCount <= 4 {
		order = 1
	}

	g := &Graph{
		Nodes: make([]Node, nodeCount),
		Edges: make([]Edge, 0),
		Order: order,
		SeedN: SEEDN,
	}

	segments := map[byte]int{
		'a': 1,
		'b': 1,
		'c': 1,
		'd': 1,
	}
	amountOfNodesInSegment := int(math.Pow(4, float64(order)) / 4)

	tmpNodes := nodeCount - 4
	for c := range chars {
		for range tmpNodes {
			if segments[chars[c]] >= amountOfNodesInSegment {
				break
			}
			segments[chars[c]]++
			tmpNodes--
		}
	}

	id := 1
	for k, v := range segments {
		for i := range v {
			index := make([]int, order)
			orderMap := alphabet[byte(k)]

			tmp := i

			for j := order - 1; j >= 0; j-- {
				digit := tmp % SEEDN
				index[j] = int(orderMap[digit] - 'a')
				tmp /= SEEDN
			}

			posX, posY := getNodesCoords(k, index)

			g.Nodes[id-1] = Node{
				ID:    id,
				Index: index,
				X:     posX,
				Y:     posY,
				Addr:  indexToAddr(index),
			}
			id++
		}
	}

	// for i := range g.Nodes {
	// 	g.Nodes[i].X = rand.Float64() * WIDTH
	// 	g.Nodes[i].Y = rand.Float64() * HEIGHT
	// }

	// offsetX := float64(0)
	// offsetY := float64(0)

	// for segment := range 4 {
	// 	_ = segment
	//
	// 	for i := 0; i < amountOfNodesInSegment && ; i++ {
	// 		_ = i
	// 	}
	// 	// posX
	// 	// posY
	// }

	// halfX := width / 2.0
	// halfY := height / 2.0
	// switch id {
	// case 0:
	// 	halfX = 0
	// 	halfY = 0
	// case 1:
	// 	halfY = 0
	// case 2:
	// 	halfX = 0
	// }

	// edges := []Edge{
	// 	{Source: 1, Target: 2, Rank: getEdgeRank(g.Nodes[0].Index, g.Nodes[1].Index)},
	// 	{Source: 2, Target: 3, Rank: getEdgeRank(g.Nodes[1].Index, g.Nodes[2].Index)},
	// 	{Source: 3, Target: 4, Rank: getEdgeRank(g.Nodes[2].Index, g.Nodes[3].Index)},
	// 	{Source: 4, Target: 1, Rank: getEdgeRank(g.Nodes[3].Index, g.Nodes[0].Index)},
	// 	{Source: 1, Target: 3, Rank: getEdgeRank(g.Nodes[0].Index, g.Nodes[2].Index)},
	// 	{Source: 2, Target: 4, Rank: getEdgeRank(g.Nodes[1].Index, g.Nodes[3].Index)},
	// }
	// g.Edges = append(g.Edges, edges...)

	// nextID := 5
	// halfX := width / 2.0
	// halfY := height / 2.0
	// for i := range 4 {
	// 	u := g.Nodes[i]
	// 	v := g.Nodes[(i+1)%4]
	//
	// 	path := subdivideEdge(u, v, order, &nextID, halfX, halfY, order)
	// 	g.Nodes = append(g.Nodes, path...)
	// }

	return g
}

func getNodesCoords(segment byte, index []int) (float64, float64) {
	offx := WIDTH / 3
	offy := HEIGHT / 3
	coef := 1.

	switch segment {
	case 'a':
		offsetX := float64(0)
		offsetY := float64(0)

		for i := 1; i < len(index); i++ {
			switch index[i] {
			case 'a' - 'a':
				if allEqual(index) {
					break
				}
				offsetX += offx * coef
				offsetY += offy * coef
			case 'b' - 'a':
				offsetX += offx * coef
			case 'c' - 'a':
				offsetY += offy * coef
			case 'd' - 'a':
				offsetX += offx * coef
				offsetY += offy * coef
			}

			coef *= 0.75
		}

		return offsetX, offsetY
	case 'b':
		offsetX := WIDTH
		offsetY := float64(0)

		for i := 1; i < len(index); i++ {
			switch index[i] {
			case 'a' - 'a':
				offsetX -= offx * coef
			case 'c' - 'a':
				offsetX -= offx * coef
				offsetY += offy * coef
			case 'd' - 'a':
				offsetY += offy * coef
			}
		}

		return offsetX, offsetY
	case 'c':
		offsetX := float64(0)
		offsetY := HEIGHT

		for i := 1; i < len(index); i++ {
			switch index[i] {
			case 'a' - 'a':
				offsetY -= offy * coef
			case 'b' - 'a':
				offsetX += offx * coef
				offsetY -= offy * coef
			case 'd' - 'a':
				offsetX += offx * coef
			}
		}

		return offsetX, offsetY
	case 'd':
		offsetX := WIDTH
		offsetY := HEIGHT

		for i := 1; i < len(index); i++ {
			switch index[i] {
			case 'a' - 'a':
				offsetX -= offx * coef
				offsetY -= offy * coef
			case 'b' - 'a':
				offsetY -= offy * coef
			case 'c' - 'a':
				offsetX -= offx * coef
			}
		}

		return offsetX, offsetY
	}
	return 0, 0
}

func allEqual(arr []int) bool {
	if len(arr) == 0 {
		return true
	}

	first := arr[0]
	for _, v := range arr[1:] {
		if v != first {
			return false
		}
	}
	return true
}

// func computeRecursive(nodes []Node, seedN, order int, offsetX, offsetY, sizeX, sizeY float64) {
// 	if order < 1 || len(nodes) == 0 {
// 		return
// 	}
//
// 	if order == 1 {
// 		halfX := sizeX / 2.0
// 		halfY := sizeY / 2.0
//
// 		positions := [4][2]float64{
// 			{offsetX + halfX/2, offsetY + halfY/2},
// 			{offsetX + halfX*1.5, offsetY + halfY/2},
// 			{offsetX + halfX/2, offsetY + halfY*1.5},
// 			{offsetX + halfX*1.5, offsetY + halfY*1.5},
// 		}
//
// 		for i := range nodes {
// 			if i < len(positions) {
// 				nodes[i].X = positions[i][0]
// 				nodes[i].Y = positions[i][1]
// 			}
// 		}
// 		return
// 	}
//
// 	halfX := sizeX / 2.0
// 	halfY := sizeY / 2.0
//
// 	quadrants := [4][2]float64{
// 		{offsetX, offsetY},
// 		{offsetX + halfX, offsetY},
// 		{offsetX, offsetY + halfY},
// 		{offsetX + halfX, offsetY + halfY},
// 	}
//
// 	subtreeCapacity := 1
// 	for i := 1; i < order; i++ {
// 		subtreeCapacity *= seedN
// 	}
//
// 	for i := range seedN {
// 		startIdx := i * subtreeCapacity
//
// 		if startIdx >= len(nodes) {
// 			break
// 		}
//
// 		endIdx := min(startIdx+subtreeCapacity, len(nodes))
//
// 		computeRecursive(
// 			nodes[startIdx:endIdx], seedN, order-1,
// 			quadrants[i][0], quadrants[i][1],
// 			halfX, halfY,
// 		)
// 	}
// }

func GenerateRandomLayout(g *Graph, width, height float64) {
	for i := range g.Nodes {
		g.Nodes[i].X = rand.Float64() * width
		g.Nodes[i].Y = rand.Float64() * height
	}
}
