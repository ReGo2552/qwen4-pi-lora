'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./pan-pot.js');
const source = "0.5";
const option = "-100";
assert.equal(String(calculate(source, option)), "0.500 / 0.000");
console.log("pan-pot: public example OK");
