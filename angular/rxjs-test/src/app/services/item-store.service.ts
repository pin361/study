import { Injectable } from "@angular/core";
import { Observable, Subject } from "rxjs";
import { TItems } from "../model";

@Injectable({ providedIn: 'root' })
export class ItemStoreService {
  private readonly itemsSub = new Subject<TItems>();
  readonly items$: Observable<TItems> = this.itemsSub.asObservable();

  updateItems(items: TItems): void {
    this.itemsSub.next(items);
  }
}
