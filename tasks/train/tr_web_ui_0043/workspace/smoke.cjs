'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./right-angle-pins.js');
const source = [];
const option = "every";
assert.equal(String(calculate(source, option)), "0");
console.log("right-angle-pins: public example OK");
