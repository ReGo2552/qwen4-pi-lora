'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./trick-led.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "table empty");
console.log("trick-led: public example OK");
