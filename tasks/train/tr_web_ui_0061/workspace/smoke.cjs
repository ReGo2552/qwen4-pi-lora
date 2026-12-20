'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./ink-pad.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "blank / 3");
console.log("ink-pad: public example OK");
