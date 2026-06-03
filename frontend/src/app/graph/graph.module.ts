import { NgModule } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { provideHttpClient } from '@angular/common/http';
import { GraphComponent } from './components/graph/graph.component';

@NgModule({
  declarations: [GraphComponent],
  imports: [CommonModule, FormsModule],
  exports: [GraphComponent],
  providers: [provideHttpClient()],
})
export class GraphModule {}
