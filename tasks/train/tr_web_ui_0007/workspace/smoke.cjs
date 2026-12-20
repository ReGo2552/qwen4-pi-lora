'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./contour-syllables.js');
const source = "60 64 58";
const option = "1";
assert.equal(String(calculate(source, option)), "↑↓");
console.log("contour-syllables: public example OK");
