import {
  Component,
  ElementRef,
  ViewChild,
  AfterViewInit,
  OnDestroy,
} from '@angular/core';
import cytoscape from 'cytoscape';
import { GraphService } from '../../graph.service';
import { Graph, GraphNode } from '../../../../models/graph.model';

@Component({
  selector: 'app-graph',
  templateUrl: './graph.component.html',
  standalone: false,
  styleUrls: ['./graph.component.css'],
})
export class GraphComponent implements AfterViewInit, OnDestroy {
  @ViewChild('graphContainer') graphContainer!: ElementRef;

  nodeCount = 64;
  seedN = 4;
  currentGraph: Graph | null = null;
  selectedNode: GraphNode | null = null;
  showEdges = false;

  // Массив символов для визуализации иерархического индекса
  readonly chars = ['a', 'b', 'c', 'd', 'e', 'f'];

  private cy: any = null;

  getPresetNodeCounts(): number[] {
    return [10, 25, 64, 100, 256, 500, 1024];
  }

  constructor(private graphService: GraphService) {}

  ngAfterViewInit(): void {
    this.initCytoscape();
  }

  ngOnDestroy(): void {
    if (this.cy) {
      this.cy.destroy();
    }
  }

  private initCytoscape(): void {
    this.cy = cytoscape({
      container: this.graphContainer.nativeElement,
      style: [
        {
          selector: 'node',
          style: {
            'background-color': '#666',
            label: '',
            width: 16,
            height: 16,
            'border-width': 2,
            'border-color': '#333',
          },
        },
        {
          selector: 'edge',
          style: {
            width: 2,
            'line-color': '#888',
            'curve-style': 'bezier',
            opacity: 0.8,
          },
        },
        {
          selector: 'node:selected',
          style: {
            'border-width': 4,
            'border-color': '#ff0000',
          },
        },
        {
          selector: 'edge.highlighted',
          style: {
            width: 4,
            'line-color': '#ff0000',
          },
        },
      ],
      layout: { name: 'preset' },
      userZoomingEnabled: true,
      userPanningEnabled: true,
      boxSelectionEnabled: true,
    });

    this.cy.on('tap', 'node', (evt: any) => {
      const nodeData = evt.target.data();

      // Преобразуем строковый ID из Cytoscape к числу
      const nodeId = parseInt(nodeData.id, 10);

      this.selectedNode =
        this.currentGraph?.nodes.find((n) => n.id === nodeId) || null;

      console.log('Selected node:', this.selectedNode);

      this.cy.elements().removeClass('highlighted');
      evt.target.neighborhood('edge').addClass('highlighted');
    });

    this.cy.on('tap', (evt: any) => {
      if (evt.target === this.cy) {
        this.selectedNode = null;
        this.cy.elements().removeClass('highlighted');
      }
    });
  }

  generate(): void {
    this.showEdges = false;
    this.graphService.generate(this.nodeCount, this.seedN).subscribe((g) => {
      this.currentGraph = g;
      this.render();
    });
  }

  buildNetwork(): void {
    this.showEdges = true;
    this.render();
  }

  normalize(): void {
    if (!this.currentGraph) return;
    this.showEdges = true;
    this.graphService
      .getNormalized(this.nodeCount, this.seedN)
      .subscribe((g) => {
        this.currentGraph = g;
        this.render();
      });
  }

  private render(): void {
    if (!this.currentGraph || !this.cy) return;

    const colors = [
      '#e6194B',
      '#3cb44b',
      '#ffe119',
      '#4363d8',
      '#f58231',
      '#911eb4',
    ];
    const rankColors: { [key: number]: string } = {
      1: '#2196F3',
      2: '#4CAF50',
      3: '#FF9800',
      4: '#F44336',
      5: '#9C27B0',
    };

    this.cy.elements().remove();

    // Передаём addr в data для каждого узла
    const nodes = this.currentGraph.nodes.map((n) => ({
      data: {
        id: n.id.toString(),
        addr: n.addr,
        index: n.index,
        tooltip: `Узел #${n.id}\nАдрес: ${n.addr}\nИндекс: [${n.index.join(', ')}]`,
      },
      position: { x: n.x, y: n.y },
      style: {
        'background-color': colors[n.index[0] % colors.length],
      },
    }));

    const edges = this.showEdges
      ? this.currentGraph.edges.map((e, i) => ({
          data: {
            id: `e${i}`,
            source: e.source.toString(),
            target: e.target.toString(),
            rank: e.rank,
            is_old: e.is_old,
          },
          style: {
            'line-color': rankColors[e.rank] || '#888',
            opacity: e.is_old ? 0.5 : 0.9,
          },
        }))
      : [];

    this.cy.add(nodes);
    if (this.showEdges) {
      this.cy.add(edges);
    }

    this.cy.fit(null, 50);
    this.selectedNode = null;
  }
}
