'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./peg-shuffle.js');
const source = [];
const option = "A1";
assert.equal(String(calculate(source, option)), "none");
console.log("peg-shuffle: public example OK");
