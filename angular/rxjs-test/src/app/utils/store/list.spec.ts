import { List } from './list';
import { IListItem } from './store.interface';

interface TTestItem extends IListItem<TTestItem> {
  key: string;
  prev?: TTestItem;
  next?: TTestItem;
}

const item1 = { key: '1' };
const item2 = { key: '2' };
const item3 = { key: '3' };

describe('List', () => {
  let list: List<TTestItem>;

  beforeEach(() => {
    list = new List<TTestItem>()
      .add(item1)
      .add(item2)
      .add(item3);
  })

  it('get()', () => {
    expect(list.get('1')).toEqual(item1);
    expect(list.get('2')).toEqual(item2);
    expect(list.get('3')).toEqual(item3);
  });

  describe('remove()', () => {
    it('remove head item', () => {
      list.remove(item1);

      expect(list.get('1')).toBeNull();
      expect(list.get('2')).toEqual(item2);
      expect(list.get('3')).toEqual(item3);
    });

    it('remove item between H & T', () => {
      list.remove(item2);

      expect(list.get('1')).toEqual(item1);
      expect(list.get('2')).toBeNull()
      expect(list.get('3')).toEqual(item3);
    });

    it('remove tail item', () => {
      list.remove(item3);

      expect(list.get('1')).toEqual(item1);
      expect(list.get('2')).toEqual(item2);
      expect(list.get('3')).toBeNull()
    });

    it('remove one by one', () => {
      list.remove(item1);
      list.remove(item2);
      list.remove(item3);

      expect(list.get('1')).toBeNull();
      expect(list.get('2')).toBeNull();
      expect(list.get('3')).toBeNull();
    });
  });

  describe('removeByKey()', () => {
    it('remove head item', () => {
      list.removeByKey('1');

      expect(list.get('1')).toBeNull();
      expect(list.get('2')).toEqual(item2);
      expect(list.get('3')).toEqual(item3);
    });

    it('remove item between H & T', () => {
      list.removeByKey('2');

      expect(list.get('1')).toEqual(item1);
      expect(list.get('2')).toBeNull()
      expect(list.get('3')).toEqual(item3);
    });

    it('remove tail item', () => {
      list.removeByKey('3');

      expect(list.get('1')).toEqual(item1);
      expect(list.get('2')).toEqual(item2);
      expect(list.get('3')).toBeNull()
    });
  });

  it('iterate()', () => {
    list.iterate(null, (item: TTestItem, idx: number) => {
      expect(item.key).toBe((idx + 1).toString());
    })
  });
});
