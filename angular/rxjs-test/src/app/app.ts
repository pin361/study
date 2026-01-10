import { ChangeDetectionStrategy, Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ItemActionService } from './services/item-action.service';
import { map, Observable } from 'rxjs';
import { IItemUIModel } from './model/ui.model';
import { UIUtils } from './utils/ui/createStyleModel';
import { ItemViewModelService } from './services/item-view-model.service';
import { ItemComponent } from './components/item.component';
import { IItemModel, TItems } from './model';
import { ItemStoreService } from './services/item-store.service';

@Component({
  selector: 'app-root',
  template: `
    <button (click)="addItem()">add</button>

    @for(viewModel of viewModels | keyvalue; track viewModel.key) {
      <app-item
        [viewModel]="viewModel.value | async"
        (click)="itemClick(viewModel.key)">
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
export class AppComponent123 {
  readonly items$: Observable<IItemUIModel[]>;
  readonly viewModels: Map<string, Observable<IItemUIModel>>;

  constructor(
    private itemActionService: ItemActionService,
    private itemStoreService: ItemStoreService,
    private itemViewModelService: ItemViewModelService,
  ) {
    this.viewModels = this.itemViewModelService.getItems();

    this.items$ = this.itemStoreService.items$.pipe(
      map((items: TItems): IItemUIModel[] => {
        const result: IItemUIModel[] = [];

        items.forEach((item: IItemModel): void => {
          result.push(UIUtils.createItemUIModel(item));
        });

        return result;
      }),
    );
  }

  addItem(): void {
    this.itemActionService.addDefaultItem();
  }

  itemClick(key: string): void {
    this.itemActionService.toggleSelection(key);
  }
}
