import { IListItem } from "./store.interface";

export class List<T extends IListItem<T>> {
  private head: T | null = null;
  private tail: T | null = null;

  add(item: T): this {
    if(!this.head) {
      this.head = item;
      this.tail = item;

      return this;
    }

    if(this.head === this.tail) {
      this.head.next = item

      item.prev = this.head;

      this.tail = item;
    } else {
      const prev = this.tail;
      this.tail = item;

      if(prev) {
        prev.next = this.tail;
        this.tail.prev = prev;
      }
    }

    return this;
  }

  get(key: string): T | null {
    let result: T | null = null;
    let current = this.head;

    while(current) {
      const next = current?.next as T;

      if(current.key === key) {
        result = current;

        break;
      }

      current = next;
    }

    return result;
  }

  remove(item: T): void {
    const prev = item.prev;
    const next = item.next;

    if(prev && next) {
      prev.next = next;
      next.prev = prev;
    } else if(prev) {
      prev.next = undefined;
    } else if(next) {
      next.prev = undefined;
      this.head = next;
    } else {
      this.head = null;
    }
  }

  removeByKey(key: string): void {
    const item = this.get(key);

    if(item) {
      this.remove(item);
    }
  }

  iterate(from: T | null, fn: (item: T, idx: number) => void): void {
    let current = from || this.head;
    let idx = 0;

    while(current) {
      const next = current?.next as T;

      fn(current, idx++);

      current = next;
    }
  }
}
