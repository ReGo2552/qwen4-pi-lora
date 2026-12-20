'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./spiral-reader.js');
const source = [];
const option = "forward";
assert.equal(String(calculate(source, option)), "none");
console.log("spiral-reader: public example OK");
