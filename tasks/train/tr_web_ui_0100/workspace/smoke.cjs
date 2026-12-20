'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./pingpong-cel.js');
const source = "3";
const option = "0";
assert.equal(String(calculate(source, option)), "1 → 2");
console.log("pingpong-cel: public example OK");
