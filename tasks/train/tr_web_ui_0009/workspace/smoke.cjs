'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./meter-scan.js');
const source = "Su";
const option = "Su";
assert.equal(String(calculate(source, option)), "match");
console.log("meter-scan: public example OK");
