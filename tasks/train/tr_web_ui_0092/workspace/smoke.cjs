'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./juice-blend.js');
const source = "1";
const option = "1";
assert.equal(String(calculate(source, option)), "14.00%");
console.log("juice-blend: public example OK");
