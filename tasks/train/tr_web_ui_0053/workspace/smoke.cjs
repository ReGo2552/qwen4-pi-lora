'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./ink-cure.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "0/0");
assert.equal(String(calculate([["coat", ""], ["advance", "2"], ["coat", ""]], "")), "2/2");
console.log("ink-cure: public example OK");
