'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./proof-swap.js');
const source = "mat";
const option = "mta";
assert.equal(String(calculate(source, option)), "2↔3");
console.log("proof-swap: public example OK");
