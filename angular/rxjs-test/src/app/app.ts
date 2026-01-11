import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ItemActionService } from './services/item-action.service';
import { Observable } from 'rxjs';
import { IItemUIModel } from './model/ui.model';
import { ItemViewModelService } from './services/item-view-model.service';
import { ItemComponent } from './components/item.component';

@Component({
  selector: 'app-root',
  template: `
    <button (click)="addItem()">add</button>
    <button (click)="removeSelected()">remove</button>
    <button (click)="generateItems()">generate</button>

    @for(viewModel of viewModels | keyvalue; track viewModel.key) {
      <app-item
        [viewModel]="viewModel.value | async"
        (click)="itemClick(viewModel.key)"
        (mouseenter)="onMouseEnter(viewModel.key)"
      >
      </app-item>
    }
  `,
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    CommonModule,
    ItemComponent,
  ],
})
export class AppComponent {
  readonly viewModels: Map<string, Observable<IItemUIModel>>;

  constructor(
    private itemActionService: ItemActionService,
    private itemViewModelService: ItemViewModelService,
    private cdr: ChangeDetectorRef,
  ) {
    this.viewModels = this.itemViewModelService.getItems();
  }

  addItem(): void {
    this.itemActionService.addItem();
  }

  removeSelected(): void {
    this.itemActionService.removeSelected();
  }

  // DEBUG
  generateItems(): void {
    for(let i = 0; i < 48; ++i) {
      setTimeout(() => {
        this.itemActionService.addItem();

        this.cdr.markForCheck();
      }, i * 16);
    }
  }

  itemClick(key: string): void {
    this.itemActionService.toggleSelection(key);
  }

  onMouseEnter(key: string): void {
    // this.itemActionService.incWidth(key, 2);
    // this.itemActionService.decWidth(key, 10, 20);
  }
}
