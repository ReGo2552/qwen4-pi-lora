'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./caption-phases.js');
const source = "abc";
const option = "xy";
assert.equal(String(calculate(source, option)), "6 ticks");
console.log("caption-phases: public example OK");
