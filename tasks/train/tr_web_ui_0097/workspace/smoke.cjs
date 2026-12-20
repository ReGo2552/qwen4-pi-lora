'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./fraction-rule.js');
const source = "11";
const option = "4";
assert.equal(String(calculate(source, option)), "2 3/4");
console.log("fraction-rule: public example OK");
