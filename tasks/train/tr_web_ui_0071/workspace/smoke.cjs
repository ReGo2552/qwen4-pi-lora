'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./ring-tablet.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "........ @ 1");
console.log("ring-tablet: public example OK");
