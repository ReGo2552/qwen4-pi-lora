'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./thread-bridges.js');
const source = [];
const option = "single";
assert.equal(String(calculate(source, option)), "0");
console.log("thread-bridges: public example OK");
