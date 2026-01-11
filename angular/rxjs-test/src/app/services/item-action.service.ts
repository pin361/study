import { Injectable } from "@angular/core";
import { ItemModelService } from "./item-model.service";
import { ItemCreator } from "../utils/item-creator";
import { ItemCalculatorService } from "./item-calculator.service";
import { ItemViewModelService } from "./item-view-model.service";
import { TItemProperty } from "../model/ui.model";
import { ItemStoreService } from "./item-store.service";
import { IItemModel } from "../model";
import { DEFAULT_ITEM_WIDTH } from "../consts";

@Injectable({ providedIn: 'root' })
export class ItemActionService {
  constructor(
    private itemModelService: ItemModelService,
    private itemViewModelService: ItemViewModelService,
    private itemCalculatorService: ItemCalculatorService,
    private itemStoreService: ItemStoreService,
  ) {
  }

  addItem(): void {
    const itemModel = ItemCreator.createDefaultItem();

    this.itemCalculatorService.freePositioning(itemModel, this.itemModelService.getItems());

    // TODO extract
    const key = this.itemModelService.add(itemModel);
    this.itemViewModelService.updateItem(key);

    this.itemStoreService.updateItems(this.itemModelService.getItems());
  }

  removeItem(key: string): void {
    this.itemModelService.remove(key);

    this.itemViewModelService.removeItems([key]);
  }

  removeSelected(): void {
    const keys = this.itemModelService.removeSelected();

    this.itemViewModelService.removeItems(keys);
  }

  toggleSelection(key: string): void {
    this.itemModelService.toggleSelection(key);
    this.itemViewModelService.updateItem(key);
  }

  incWidth(key: string, delta: number, maxWidth = DEFAULT_ITEM_WIDTH): void {
    const item = this.itemModelService.get(key);

    if(!item) return;

    const newWidth = item.width + delta;

    if(newWidth <= maxWidth) {
      this.setWidth(key, newWidth);
    }
  }

  decWidth(key: string, delta: number, minWidth = 0): void {
    const item = this.itemModelService.get(key);

    if(!item) return;

    const newWidth = item.width - delta;

    if(newWidth >= minWidth) {
      this.setWidth(key, newWidth);
    }
  }

  setWidth(key: string, width: number): void {
    const currentWidth = this.getProperty<number>(key, 'width');

    if(currentWidth === width) {
      return;
    }

    this.updateProperty(key, 'width', width);

    const item = this.itemModelService.get(key);

    if(item) {
      const keys2update = [
        key,
        ...this.itemCalculatorService.shiftNextItems(item)
      ];

      this.itemViewModelService.updateItems(keys2update);
    }
  }

  private updateProperty<T>(key: string, property: TItemProperty, value: T): void {
    // TODO extract
    const item = this.itemModelService.get(key);

    if(item) {
      item[property] = value as never;
    }
  }

  // TODO extract
  private getProperty<T>(key: string, property: TItemProperty): T {
    const item = this.itemModelService.get(key);

    return item?.[property] as T;
  }
}
