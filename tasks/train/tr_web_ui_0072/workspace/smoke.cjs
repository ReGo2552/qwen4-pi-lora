'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./postfix-pad.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "empty");
console.log("postfix-pad: public example OK");
