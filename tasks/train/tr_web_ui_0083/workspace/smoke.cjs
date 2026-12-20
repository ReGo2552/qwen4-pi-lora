'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./counter-oscillator.js');
const source = "10";
const option = "0";
assert.equal(String(calculate(source, option)), "10.00 mm");
console.log("counter-oscillator: public example OK");
