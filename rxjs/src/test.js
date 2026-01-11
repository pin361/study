"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
var rxjs_1 = require("rxjs");
console.log('rxjs - test');
var subs = new Set();
var obs$ = new rxjs_1.Observable(function (sub) {
    subs.add(sub);
    sub.add(function () {
        console.log('obs teardown');
        subs.delete(sub);
    });
});
var counter = 0;
setInterval(function () {
    console.log('subs length', subs.size);
    subs.forEach(function (sub) {
        sub.next(++counter);
    });
}, 1000);
obs$.pipe((0, rxjs_1.take)(3), (0, rxjs_1.finalize)(function () {
    console.log('obs1 completed');
})).subscribe(function (result) {
    console.log('obs1', result);
    console.log('---');
});
obs$.subscribe(function (result) {
    console.log('obs2', result);
});
