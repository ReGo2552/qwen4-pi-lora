'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./calligraphy-slant.js');
const source = "10 30";
const option = "0";
assert.equal(String(calculate(source, option)), "10 30");
console.log("calligraphy-slant: public example OK");
