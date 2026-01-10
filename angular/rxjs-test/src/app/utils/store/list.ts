export interface IListItem<T> {
  prev?: T;
  next?: T;
  key: string;
}

export class List<T extends IListItem<T>> {
  private head: T | null = null;

  get(key: string): T | null {
    return this.findByKey(key, this.head);
  }

  add(item: T): void {
    if(!this.head) {
      this.head = item;
    }

    this.head.next = item;

    item.prev = this.head;

    this.head = item;
  }

  private findByKey(key: string, current: T | null): T | null {
    if(current === null) {
      return null;
    }

    return current.key === key ? current : this.findByKey(key, current.next as T);
  }
}
