'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./tile-font.js');
const source = [];
const option = "msb";
assert.equal(String(calculate(source, option)), "0000");
console.log("tile-font: public example OK");
