package fractal

import (
	// "math"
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
	order := graphOrder(nodeCount)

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

	g.Edges = buildPrefractalEdges(g.Nodes)

	return g
}

func ComputeLayout(nodeCount int) *Graph {
	order := graphOrder(nodeCount)

	g := &Graph{
		Nodes: make([]Node, nodeCount),
		Edges: make([]Edge, 0),
		Order: order,
		SeedN: SEEDN,
	}

	segmentSizes := make([]int, SEEDN)
	for segment := range SEEDN {
		segmentSizes[segment] = 1
	}

	segmentCapacity := intPow(SEEDN, order-1)
	remaining := nodeCount - SEEDN
	for remaining > 0 {
		progress := false
		for segment := 0; segment < SEEDN && remaining > 0; segment++ {
			chunkStart := (segmentSizes[segment] / SEEDN) * SEEDN
			chunkEnd := min(chunkStart+SEEDN, segmentCapacity)
			toAdd := min(chunkEnd-segmentSizes[segment], remaining)
			if toAdd == 0 {
				continue
			}
			segmentSizes[segment] += toAdd
			remaining -= toAdd
			progress = true
		}
		if !progress {
			break
		}
	}

	id := 1
	for segmentNumber, segment := range chars {
		for i := range segmentSizes[segmentNumber] {
			index := buildIndex(segment, i, order)

			posX, posY := getNodesCoords(index)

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

	g.Edges = buildPrefractalEdges(g.Nodes)

	return g
}

func buildIndex(segment byte, position, order int) []int {
	index := make([]int, order)
	if order == 0 {
		return index
	}

	index[0] = int(segment - 'a')
	divisor := 1
	for range order - 2 {
		divisor *= SEEDN
	}

	previous := segment
	for i := 1; i < order; i++ {
		digit := position / divisor % SEEDN
		next := alphabet[previous][digit]
		index[i] = int(next - 'a')
		previous = next

		if divisor > 1 {
			divisor /= SEEDN
		}
	}

	return index
}

func graphOrder(nodeCount int) int {
	if nodeCount <= 0 {
		return 0
	}

	order := 1
	capacity := SEEDN
	for capacity < nodeCount {
		capacity *= SEEDN
		order++
	}

	return order
}

func buildPrefractalEdges(nodes []Node) []Edge {
	if len(nodes) == 0 {
		return nil
	}

	nodeByAddr := make(map[string]int, len(nodes))
	for _, node := range nodes {
		nodeByAddr[node.Addr] = node.ID
	}

	order := len(nodes[0].Index)
	edges := make([]Edge, 0)
	seen := make(map[[3]int]bool)
	for split := order - 1; split >= 0; split-- {
		prefixCount := intPow(SEEDN, split)
		suffixLength := order - split - 1

		for prefixNumber := range prefixCount {
			prefix := baseIndex(prefixNumber, split)
			for left := range SEEDN {
				for right := left + 1; right < SEEDN; right++ {
					leftIndex := prefractalEdgeIndex(prefix, left, right, suffixLength)
					rightIndex := prefractalEdgeIndex(prefix, right, left, suffixLength)

					leftID, leftExists := nodeByAddr[indexToAddr(leftIndex)]
					if !leftExists {
						leftID, leftExists = firstNodeInSegment(nodes, prefix, left)
					}
					rightID, rightExists := nodeByAddr[indexToAddr(rightIndex)]
					if !rightExists {
						rightID, rightExists = firstNodeInSegment(nodes, prefix, right)
					}
					if !leftExists || !rightExists || leftID == rightID {
						continue
					}
					if leftID > rightID {
						leftID, rightID = rightID, leftID
					}
					rank := order - split
					key := [3]int{leftID, rightID, rank}
					if seen[key] {
						continue
					}
					seen[key] = true

					edges = append(edges, Edge{
						Source: leftID,
						Target: rightID,
						Rank:   rank,
					})
				}
			}
		}
	}

	return edges
}

func firstNodeInSegment(nodes []Node, prefix []int, segment int) (int, bool) {
	for _, node := range nodes {
		if len(node.Index) <= len(prefix) || node.Index[len(prefix)] != segment {
			continue
		}

		matchesPrefix := true
		for i, digit := range prefix {
			if node.Index[i] != digit {
				matchesPrefix = false
				break
			}
		}
		if matchesPrefix {
			return node.ID, true
		}
	}

	return 0, false
}

func prefractalEdgeIndex(prefix []int, head, tail, suffixLength int) []int {
	index := make([]int, len(prefix)+suffixLength+1)
	copy(index, prefix)
	index[len(prefix)] = head
	for i := len(prefix) + 1; i < len(index); i++ {
		index[i] = tail
	}
	return index
}

func baseIndex(number, length int) []int {
	index := make([]int, length)
	for i := length - 1; i >= 0; i-- {
		index[i] = number % SEEDN
		number /= SEEDN
	}
	return index
}

func intPow(base, exponent int) int {
	result := 1
	for range exponent {
		result *= base
	}
	return result
}

func getNodesCoords(index []int) (float64, float64) {
	if len(index) == 0 {
		return 0, 0
	}

	corners := [SEEDN][2]float64{
		{0, 0},
		{1, 0},
		{0, 1},
		{1, 1},
	}

	segment := index[0]
	x := corners[segment][0] * WIDTH
	y := corners[segment][1] * HEIGHT
	stepX := WIDTH / 3
	stepY := HEIGHT / 3
	coefficient := 1.0

	for _, digit := range index[1:] {
		x += (corners[digit][0] - corners[segment][0]) * stepX * coefficient
		y += (corners[digit][1] - corners[segment][1]) * stepY * coefficient
		coefficient *= 0.40
	}

	return x, y
}

func GenerateRandomLayout(g *Graph, width, height float64) {
	for i := range g.Nodes {
		g.Nodes[i].X = rand.Float64() * width
		g.Nodes[i].Y = rand.Float64() * height
	}
}
