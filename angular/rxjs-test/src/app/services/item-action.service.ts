import { Injectable } from "@angular/core";
import { ItemModelService } from "./item-model.service";
import { Observable, Subject } from "rxjs";
import { ItemCreator } from "../utils/item-creator";
import { ItemCalculatorService } from "./item-calculator.service";
import { ItemViewModelService } from "./item-view-model.service";
import { TItemProperty } from "../model/ui.model";
import { TItems } from "../model";
import { ItemStoreService } from "./item-store.service";

@Injectable({ providedIn: 'root' })
export class ItemActionService {
  constructor(
    private itemModelService: ItemModelService,
    private itemViewModelService: ItemViewModelService,
    private itemCalculatorService: ItemCalculatorService,
    private itemStoreService: ItemStoreService,
  ) {
  }

  addDefaultItem(): void {
    const defaultItem = ItemCreator.createDefaultItem();

    this.itemCalculatorService.freePositioning(defaultItem, this.itemModelService.getItems());

    // TODO extract
    const key = this.itemModelService.add(defaultItem);
    this.itemViewModelService.updateItem(key);

    this.itemStoreService.updateItems(this.itemModelService.getItems());
  }

  toggleRemove(key: string): void {
    this.itemModelService.toggleRemove(key);
  }

  toggleSelection(key: string): void {
    this.itemModelService.toggleSelection(key);
    this.itemViewModelService.updateItem(key);
  }

  setWidth(key: string, width: number): void {
    const currentWidth = this.getProperty<number>(key, 'width');

    if(currentWidth === width) {
      return;
    }

    this.updateProperty(key, 'width', width);

    const item = this.itemModelService.get(key);

    if(item) {
      const items = this.itemModelService.getItems();
      const keys2update = [key];

      if(currentWidth < width) {
        this.itemCalculatorService.freePositioning(item, items);
      } else {
        keys2update.push(
          ...this.itemCalculatorService.shiftNextItems(item)
        );
      }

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
