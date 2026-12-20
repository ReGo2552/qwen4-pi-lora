'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./matching-hooks.js');
const source = [];
const option = "all";
assert.equal(String(calculate(source, option)), "0");
console.log("matching-hooks: public example OK");
