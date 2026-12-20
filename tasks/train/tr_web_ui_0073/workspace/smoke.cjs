'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./tie-break.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "0:0 / playing");
console.log("tie-break: public example OK");
