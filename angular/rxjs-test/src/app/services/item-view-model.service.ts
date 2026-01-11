import { Injectable } from "@angular/core";
import { IItemUIModel } from "../model/ui.model";
import { Store } from "../utils/store";
import { Observable, ReplaySubject, Subject } from "rxjs";
import { ItemModelService } from "./item-model.service";
import { UIUtils } from "../utils/ui/createStyleModel";
import { IItemModel } from "../model";

@Injectable({ providedIn: 'root' })
export class ItemViewModelService {
  private readonly store = new Store<ReplaySubject<IItemUIModel>>();

  constructor(private itemStoreService: ItemModelService) {
  }

  updateItem(key: string): void {
    const item = this.itemStoreService.get(key);

    if(item) {
      const viewModel = UIUtils.createItemUIModel(item);
      this.createViewModel$(key).next(viewModel);
    }
  }

  updateItems(keys: string[]): void {
    keys?.forEach((key: string) => {
      this.updateItem(key);
    });
  }

  removeItems(keys: string[]): void {
    keys.forEach((key: string) => {
      const viewModel$ = this.store.get(key);

      viewModel$?.unsubscribe();

      this.store.remove(key);
    })

    this.itemStoreService.getItems().forEach((item: IItemModel) => {
      this.updateItem(item.key);
    })
  }

  getItems(): Map<string, ReplaySubject<IItemUIModel>> {
    return this.store.getItems();
  }

  private createViewModel$(key: string): ReplaySubject<IItemUIModel> {
    let viewModel = this.store.get(key);

    if(!viewModel) {
      viewModel = new ReplaySubject<IItemUIModel>(1);

      this.store.add(key, viewModel);
    }

    return viewModel;
  }
}
