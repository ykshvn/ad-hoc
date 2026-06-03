import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Graph } from '../../models/graph.model';

@Injectable({ providedIn: 'root' })
export class GraphService {
  private apiUrl = 'http://localhost:6969/api';

  constructor(private http: HttpClient) {}

  generate(nodeCount: number, seedN: number): Observable<Graph> {
    return this.http.post<Graph>(`${this.apiUrl}/graph/generate`, {
      node_count: nodeCount,
      seed_n: seedN,
    });
  }

  getNormalized(node_count: number, seedN: number): Observable<Graph> {
    return this.http.get<Graph>(
      `${this.apiUrl}/graph/normalized?node_count=${node_count}&seed_n=${seedN}`,
    );
  }
}
