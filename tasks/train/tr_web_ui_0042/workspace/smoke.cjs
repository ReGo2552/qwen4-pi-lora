'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./number-lace.js');
const source = [];
const option = "A1";
assert.equal(String(calculate(source, option)), "1,2,3,4");
console.log("number-lace: public example OK");
