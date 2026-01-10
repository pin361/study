export class Store<T> {
  private readonly items = new Map<string, T>();

  getItems(): Map<string, T> {
    return this.items;
  }

  get(key: string): T | undefined {
    return this.items.get(key);
  }

  add(key: string, item: T): void {
    this.items.set(key, item);
  }
}
