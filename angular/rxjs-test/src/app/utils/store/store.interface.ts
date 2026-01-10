export interface IStoreItem {
  key: string;
}

export interface IListItem<T> {
  prev?: T;
  next?: T;
  key: string;
}
