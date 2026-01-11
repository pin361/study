import { AfterContentChecked, AfterContentInit, AfterViewChecked, AfterViewInit, ChangeDetectionStrategy, Component, DoCheck, OnChanges, OnInit, SimpleChanges } from '@angular/core';
import { TestService } from './test.service';

@Component({
  selector: 'app-root',
  template: `
    <app-test [name]="component1">
      <app-test1 [name]="contentName"></app-test1>
    </app-test>
    <app-test1 [name]="component2"></app-test1>
  `,
  styles: [],
})
export class AppComponent {
  component1 = 'component-1';
  contentName = 'component-1-content';

  component2 = 'component-2';
}
