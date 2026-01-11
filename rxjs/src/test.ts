import { finalize, Observable, Subscriber, take } from 'rxjs';

console.log('rxjs - test');

const subs = new Set<Subscriber<number>>();
const obs$ = new Observable((sub) => {
  subs.add(sub);

  sub.add(() => {
    console.log('obs teardown');
    subs.delete(sub);
  });
});

let counter = 0; 
setInterval(() => {
  console.log('subs length', subs.size);
  subs.forEach((sub) => {
    sub.next(++counter);
  });
}, 1000);

obs$.pipe(
  take(3),
  finalize(() => {
    console.log('obs1 completed');
  })
).subscribe((result) => {
    console.log('obs1', result);
    console.log('---');
});

obs$.subscribe((result) => {
    console.log('obs2', result);
});
