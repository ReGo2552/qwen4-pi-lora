'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./domino-siding.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "2-5");
console.log("domino-siding: public example OK");
