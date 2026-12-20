'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./glass-cap.js');
const source = "3";
const option = "0";
assert.equal(String(calculate(source, option)), "0.00 mL");
console.log("glass-cap: public example OK");
