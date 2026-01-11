import { AfterContentChecked, AfterContentInit, AfterViewChecked, AfterViewInit, ChangeDetectionStrategy, Component, DoCheck, Input, OnChanges, OnInit, SimpleChanges } from '@angular/core';

@Component({
  selector: 'app-test1',
  template: `
    <div>test-1 {{name}}<div>
    <app-test2>{{test2}}</app-test2>
  `,
  styles: [],
})
export class Test1Component implements OnInit, DoCheck, OnChanges {
  @Input() name = 'component-1';

  test2 = '';

  ngOnChanges(changes: SimpleChanges): void {
    this.log('ngOnChanges');
    this.test2 = `${this.name} component-2`;
  }

  ngOnInit() {
    this.log('ngOnInit');
  }

  ngDoCheck(): void {
    this.log('ngDoCheck');
  }

  ngAfterContentInit(): void {
    this.log('ngAfterContentInit');
  }

  ngAfterContentChecked(): void {
    this.log('ngAfterContentChecked');
  }

  ngAfterViewInit(): void {
    this.log('ngAfterViewInit');
  }

  ngAfterViewChecked(): void {
    this.log('ngAfterViewChecked');
  }

  private log(text: string): void {
    console.log(`${this.name} ${text}`);
  }
}
