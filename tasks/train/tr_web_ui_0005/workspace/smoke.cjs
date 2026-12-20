'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./glyph-census.js');
const source = "ABC";
const option = "CAB";
assert.equal(String(calculate(source, option)), "ready");
console.log("glyph-census: public example OK");
