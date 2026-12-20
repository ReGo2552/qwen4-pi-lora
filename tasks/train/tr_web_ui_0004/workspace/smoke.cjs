'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./tide-braid.js');
const source = "xy";
const option = "12";
assert.equal(String(calculate(source, option)), "x1y2");
console.log("tide-braid: public example OK");
