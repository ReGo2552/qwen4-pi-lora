'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./camera-ev.js');
const source = "1";
const option = "1000";
assert.equal(String(calculate(source, option)), "0.00 EV");
console.log("camera-ev: public example OK");
