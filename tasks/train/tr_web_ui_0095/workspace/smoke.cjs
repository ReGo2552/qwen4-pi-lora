'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./humid-display.js');
const source = "20";
const option = "100";
assert.equal(String(calculate(source, option)), "20.0 °C");
console.log("humid-display: public example OK");
