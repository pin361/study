import { Injectable } from "@angular/core";
import { IItemModel, TItems } from "../model";
import { ITEM_GUTTER } from "../consts";

@Injectable({ providedIn: 'root' })
export class ItemCalculatorService {
  private readonly windowWidth = window.innerWidth;
  private readonly windowHeight = window.innerHeight;

  freePositioning(addedItem: IItemModel, items: TItems): TItems {
    items.forEach((item: IItemModel) => {
      if(this.itemCrossed(addedItem, item)) {
        this.updateItemPosition(addedItem, item);

        this.freePositioning(addedItem, items);
      }
    });

    return items;
  }

  alignItems(items: TItems): Set<string> {
    const updatedKeys = new Set<string>();
    let prevItem: IItemModel;

    items.forEach((item: IItemModel) => {
      if(prevItem) {
        const currentY = item.position.y;
        const prevY = item.prev?.position.y;

        if(prevY === currentY) {
          const newX = prevItem.position.x + prevItem.width + ITEM_GUTTER;

          if(newX !== item.position.x) {
              item.position.x = newX;

              updatedKeys.add(item.key);
          }
        }
      }

      prevItem = item;
    });

    return updatedKeys;
  }

  collapseItem(item: IItemModel): Set<string> {
    item.width = -ITEM_GUTTER;

    return this.shiftNextItems(item);
  }

  shiftNextItems(prev: IItemModel): Set<string> {
    const updatedKeys = new Set<string>();

    while(prev.next) {
      let next = prev.next;

      const prevY = prev.position.y;
      const newX = prev.position.x + prev.width + ITEM_GUTTER;

      const nextX = next.position.x;

      if(prevY === next.position.y && nextX !== newX) {
        next.position.x = newX;

        updatedKeys.add(next.key);
      }

      prev = next;
    }

    return updatedKeys;
  }

  private updateItemPosition(target: IItemModel, relativeItem: IItemModel): boolean {
    const newX = target.position.x + relativeItem.width + ITEM_GUTTER;
    const newY = target.position.y + relativeItem.height + ITEM_GUTTER;

    if(newX + target.width < this.windowWidth) {
      target.position.x = newX;

      return true;
    }

    if(newY + target.height < this.windowHeight) {
      target.position.x = ITEM_GUTTER;
      target.position.y = newY;

      return true;
    }

    return false;
  }

  private itemCrossed(item1: IItemModel, item2: IItemModel): boolean {
    const sourceInsideTarget = (source: IItemModel, target: IItemModel) => {
      const x1 = source.position.x;
      const y1 = source.position.y;
      const w1 = source.width;
      const h1 = source.height;
      const x2 = target.position.x;
      const y2 = target.position.y;

      if(source === target) {
        return false;
      }

      return (x2 >= x1 && x2 <= x1 + w1) && (y2 >= y1 && y2 <= y1 + h1);
    }

    return sourceInsideTarget(item1, item2) || sourceInsideTarget(item2, item1);
  }
}
