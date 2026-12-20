'use strict';
const assert=require('node:assert/strict');
const {enclose}=require('./galley-range.js');
assert.deepEqual(enclose('aa aa',3,5),{value:'aa [aa]',start:4,end:6});
assert.deepEqual(enclose('a🌼b',3,3),{value:'a🌼[]b',start:4,end:4});
console.log('galley-range: public example OK');
