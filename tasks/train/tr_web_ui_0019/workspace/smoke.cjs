'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./loom-floats.js');
const source = "DDUUU";
const option = "U";
assert.equal(String(calculate(source, option)), "3@3");
console.log("loom-floats: public example OK");
