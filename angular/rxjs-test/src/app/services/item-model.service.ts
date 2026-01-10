import { Injectable } from "@angular/core";
import { Store } from "../utils/store";
import { List } from "../utils/store/list";
import { IItemModel } from "../model/item.model";

@Injectable({ providedIn: 'root' })
export class ItemModelService {
  private readonly store = new Store<IItemModel>();
  private readonly list = new List<IItemModel>();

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

  toggleRemove(key: string): void {
    const item = this.store.getItems().get(key);

    if(item) {
      item.deleted = !item.deleted;
    }
  }

  toggleSelection(key: string): void {
    const item = this.get(key);

    if(item) {
      item.selected = !item.selected;
    }
  }

  // iterateNextItems(fn: () => void, startFrom: IItemModel) {
  //   while(startFrom.next) {
  //     let next = startFrom.next;

  //     fn();

  //     const prevY = startFrom.position.y;
  //     const newX = startFrom.position.x + startFrom.width + GUTTER;

  //     const nextX = next.position.x;

  //     if(prevY === next.position.y && nextX !== newX) {
  //       next.position.x = newX;

  //       updatedKeys.add(next.key);
  //     }

  //     prev = next;
  //   }
  // }

  private getKey(): string {
    return `item-${this.store.getItems().size + 1}`;
  }
}
