package fractal

import "testing"

func segmentDistribution(nodeCount int) []int {
	g := ComputeLayout(nodeCount)
	sizes := make([]int, SEEDN)
	for _, node := range g.Nodes {
		sizes[node.Index[0]]++
	}
	return sizes
}

func TestComputeLayoutSegmentDistribution(t *testing.T) {
	tests := []struct {
		nodeCount int
		want      []int
	}{
		{15, []int{4, 4, 4, 3}},
		{16, []int{4, 4, 4, 4}},
		{17, []int{5, 4, 4, 4}},
		{64, []int{16, 16, 16, 16}},
	}

	for _, tt := range tests {
		got := segmentDistribution(tt.nodeCount)
		if len(got) != len(tt.want) {
			t.Fatalf("nodeCount=%d: got %v", tt.nodeCount, got)
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Fatalf("nodeCount=%d: got %v, want %v", tt.nodeCount, got, tt.want)
			}
		}
	}
}
