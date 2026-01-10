import { DEFAULT_ITEM_POSITION, DEFAULT_ITEM_SIZE } from "../consts";
import { IItemModel} from "../model";

export class ItemCreator {
  static createDefaultItem(): IItemModel {
    return {
      key: '',
      position: { ...DEFAULT_ITEM_POSITION },
      width: DEFAULT_ITEM_SIZE,
      height: DEFAULT_ITEM_SIZE,
      deleted: false,
    }
  }
}
