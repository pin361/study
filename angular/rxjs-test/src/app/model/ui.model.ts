import { IStoreItem } from "../utils/store";

export interface INoItemStyleModel {
  display: 'none';
}

export interface IItemStyleModel {
  position: 'absolute';
  display: 'inherit';
  left: string;
  top: string;
  width: string;
  height: string;
  backgroundColor?: string;
}

export type TItemProperty = 'width' | 'height';
export type TItemStyleModel = INoItemStyleModel | IItemStyleModel;
export type THtmlColor = string;

export interface IItemUIModel extends IStoreItem {
  styleModel: TItemStyleModel;
  selected?: boolean;
}
