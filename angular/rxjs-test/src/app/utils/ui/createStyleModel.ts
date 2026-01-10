import { DEFAULT_COLOR, DEFAULT_ITEM_VIEW_MODEL, SELECTED_COLOR } from "../../consts/ui.consts";
import { IItemModel } from "../../model";
import { IItemUIModel, THtmlColor } from "../../model/ui.model";

export class UIUtils {
  static createItemUIModel(model?: IItemModel): IItemUIModel {
    return model ? {
      key: model.key,
      styleModel: {
        position: 'absolute',
        display: 'inherit',
        left: `${model.position.x}px`,
        top: `${model.position.y}px`,
        width: `${model.width}px`,
        height: `${model.height}px`,
        backgroundColor: this.getItemColor(model.selected),
      },
    } : DEFAULT_ITEM_VIEW_MODEL;
  }

  private static getItemColor(selected?: boolean): THtmlColor {
    return selected ? SELECTED_COLOR : DEFAULT_COLOR;
  }
}
