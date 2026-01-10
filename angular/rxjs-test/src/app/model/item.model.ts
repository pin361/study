import { IListItem } from "../utils/store/list";

export type TItems = Map<string, IItemModel>;

export interface IPos {
  x: number;
  y: number;
}

export interface IItemModel extends IListItem<IItemModel> {
  position: IPos;
  width: number;
  height: number;
  selected?: boolean;
  deleted?: boolean;
}
