'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./scale-tare.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "0 g");
console.log("scale-tare: public example OK");
