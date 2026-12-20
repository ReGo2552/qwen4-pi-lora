'use strict';
const assert=require('node:assert/strict');
const {parseHundredths,formatHundredths}=require('./ruler-number.js');
assert.equal(parseHundredths('-4.5','en'),-450);
assert.equal(parseHundredths('-0,09','ru'),-9);
assert.equal(parseHundredths('1,2','en'),null);
assert.equal(formatHundredths(-107,'ru'),'-1,07');
console.log('ruler-number: public example OK');
