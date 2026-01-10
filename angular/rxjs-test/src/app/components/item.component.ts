import { CommonModule } from '@angular/common';
import { Component, Input } from '@angular/core';
import { IItemUIModel } from '../model/ui.model';
import { DEFAULT_ITEM_VIEW_MODEL } from '../consts/ui.consts';

@Component({
  selector: 'app-item',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div
      class="item"
      [ngStyle]="itemViewModel.styleModel">
        {{itemViewModel.key}}
      </div>
  `,
  styles: `
    .item { border-radius: 8px; }
  `,
})
export class ItemComponent {
  itemViewModel = DEFAULT_ITEM_VIEW_MODEL;

  @Input() set viewModel(value: IItemUIModel | null) {
    this.itemViewModel = value ? value : DEFAULT_ITEM_VIEW_MODEL;
  }
}
