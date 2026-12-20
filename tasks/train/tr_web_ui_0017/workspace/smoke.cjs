'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./knitting-gauge.js');
const source = "20/10";
const option = "10/4";
assert.equal(String(calculate(source, option)), "20 sts");
console.log("knitting-gauge: public example OK");
