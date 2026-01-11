import { CommonModule } from '@angular/common';
import { Component, Input } from '@angular/core';
import { IItemUIModel } from '../model/ui.model';
import { HIDDEN_ITEM_VIEW_MODEL } from '../consts/ui.consts';

@Component({
  selector: 'app-item',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div
      class="item"
      [ngStyle]="itemViewModel.styleModel">
        <div class="content">
          {{itemViewModel.key}}
        </div>
    </div>
  `,
  styleUrl: './item.component.scss'
})
export class ItemComponent {
  itemViewModel = HIDDEN_ITEM_VIEW_MODEL;

  @Input() set viewModel(value: IItemUIModel | null) {
    this.itemViewModel = value ? value : HIDDEN_ITEM_VIEW_MODEL;
  }
}
