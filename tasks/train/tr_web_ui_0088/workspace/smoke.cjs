'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./baseline-proof.js');
const source = "8";
const option = "4";
assert.equal(String(calculate(source, option)), "12 @ 8");
console.log("baseline-proof: public example OK");
