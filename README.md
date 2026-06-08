# Ad-Hoc

Interactive visualization of prefractal ad-hoc network topologies. The application generates graph structures from a hierarchical addressing scheme, lets you explore node connectivity, and applies a fractal-based layout for normalized views.

## Overview

A prefractal ad-hoc network is built from a fixed seed graph with four segments (labeled `a`, `b`, `c`, `d`). Each node receives a hierarchical address derived from its position in the structure. Edges connect nodes according to prefractal rules and are assigned ranks that reflect their level in the hierarchy.

The project provides a three-step workflow:

1. **Random layout** — generate a graph with the requested number of nodes placed at random coordinates.
2. **Build network** — reveal the prefractal edges between nodes.
3. **Normalized view** — recompute node positions using a fractal coordinate mapping so the topology reflects its underlying structure.

## Features

- Configurable node count with preset values for quick experimentation
- Interactive graph rendering with pan, zoom, and node selection
- Edge highlighting on node click, colored by rank
- Node details including hierarchical address and numeric index
- Graph statistics: node count, edge count, order, and seed size

## Architecture

The system consists of a web frontend and two Go backend services:

| Component       | Role                                             | Port |
| --------------- | ------------------------------------------------ | ---- |
| Frontend        | Angular UI with Cytoscape.js graph visualization | 4200 |
| API Gateway     | HTTP entry point, CORS, request proxying         | 6969 |
| Fractal Service | Graph generation and layout computation          | 6970 |

### API Endpoints

- `POST /api/graph/generate` — create a graph with random node positions
- `GET /api/graph/normalized` — create a graph with fractal-normalized layout

Both endpoints accept a `node_count` parameter that defines how many nodes to include.

## Prefractal Model

Nodes are indexed in base-4 using a permutation alphabet. Each digit in the index maps to one of the four seed segments, and the resulting address string (for example, `abc`) uniquely identifies a node within the graph.

Edges are derived by iterating over prefixes of increasing length. For each prefix, pairs of segments are connected at a given rank. When a target address is not present in the current node set, the edge attaches to the first available node in the corresponding segment.

The normalized layout places nodes on a fractal grid: the first index digit selects a quadrant, and subsequent digits refine the position within that quadrant using a shrinking step coefficient.

## Tech Stack

- **Frontend:** Angular 19, Cytoscape.js, RxJS
- **Backend:** Go, Chi router, Zap logger
- **Communication:** REST over HTTP with JSON payloads

## Project Structure

```
ad-hoc/
├── backend/
│   ├── api-gateway/       # HTTP gateway and reverse proxy
│   └── fractal-service/   # Prefractal graph generation logic
└── frontend/              # Angular web application
```
