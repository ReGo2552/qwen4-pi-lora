'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./button-band.js');
const source = "5";
const option = "0";
assert.equal(String(calculate(source, option)), "1");
console.log("button-band: public example OK");
