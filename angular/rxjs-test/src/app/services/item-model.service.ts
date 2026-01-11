import { Injectable } from "@angular/core";
import { Store } from "../utils/store";
import { List } from "../utils/store/list";
import { IItemModel } from "../model/item.model";
import { ItemCalculatorService } from "./item-calculator.service";
import { ITEM_GUTTER } from "../consts";

@Injectable({ providedIn: 'root' })
export class ItemModelService {
  private readonly store = new Store<IItemModel>();
  private readonly list = new List<IItemModel>();

  constructor(private itemCalculatorService: ItemCalculatorService) {
  }

  add(item: IItemModel): string {
    const key = this.getKey();

    this.store.add(key, item);
    this.list.add(item);

    item.key = key;

    return key;
  }

  get(key: string): IItemModel | undefined {
    return this.store.get(key);
  }

  getItems(): Map<string, IItemModel> {
    return this.store.getItems();
  }

  remove(key: string): void {
    const item = this.store.get(key);

    if(item) {
      this.itemCalculatorService.collapseItem(item);

      this.store.remove(item.key);
      this.list.removeByKey(item.key);
    }
  }

  removeSelected(): string[] {
    const keys: string[] = [];

    this.list.iterate(
      null,
      (item: IItemModel) => {
        if(item.selected) {
          this.remove(item.key);
          keys.push(item.key);
        }
      }
    );

    return keys;
  }

  toggleSelection(key: string): void {
    const item = this.get(key);

    if(item) {
      item.selected = !item.selected;
    }
  }

  private getKey(): string {
    const tics = new Date().getTime();
    const length = this.store.size();

    return `item-${tics}-${length}`;
  }
}
