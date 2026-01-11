import { AfterViewInit, Component, DoCheck, OnChanges, OnInit, SimpleChanges } from '@angular/core';
import { TestService } from './test.service';

@Component({
  selector: 'app-root',
  template: `
    <div>{{title}}<div>
      <!-- <div>title<div> -->
  `,
  styles: [],
  providers: [TestService],
})
export class AppComponent implements OnChanges, OnInit, DoCheck, AfterViewInit {
  title = 'ng-spec';

  ngOnChanges(changes: SimpleChanges): void {
    console.log('ngOnChanges', changes);
  }

  ngOnInit() {
    console.log('ngOnInit');
  }

  ngAfterViewInit(): void {
    console.log('ngAfterViewInit');
  }

  ngDoCheck(): void {
    console.log('ngDoCheck');
  }

  ngAfterViewChecked(): void {
    console.log('ngAfterViewChecked');
  }

  // testObj = {
  //   test() {
  //     console.log('testObj.test');
  //   }
  // };

  // constructor(private service: TestService) {
  // }

  // ngOnInit() {
  //   this.title = this.service.prepareTitle('title1');

  //   new Promise((resolve) => {
  //     setTimeout(() => {
  //       this.testObj.test();
  //       resolve(null);
  //     }, 1000);
  //   })
  // }

  // testSpyOn() {
  //   this.title = this.service.prepareTitle('title2');
  // }
}
