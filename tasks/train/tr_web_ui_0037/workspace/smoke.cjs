'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./quadrant-finder.js');
const source = [];
const option = "2";
assert.equal(String(calculate(source, option)), "none");
console.log("quadrant-finder: public example OK");
