'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./seam-allowance.js');
const source = "10x12";
const option = "0,0,0,0";
assert.equal(String(calculate(source, option)), "10x12");
console.log("seam-allowance: public example OK");
