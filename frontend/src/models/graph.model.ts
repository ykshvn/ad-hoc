export interface GraphNode {
  id: number;
  addr: string; // Буквенный адрес: "a", "ab", "abc"
  index: number[]; // Числовой индекс: [0], [0,1], [0,1,2]
  x: number;
  y: number;
}

export interface GraphEdge {
  source: number;
  target: number;
  rank: number;
  is_old: boolean;
}

export interface Graph {
  nodes: GraphNode[];
  edges: GraphEdge[];
  order: number;
  seed_n: number;
}
