'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./draft-pleats.js');
const source = "9";
const option = "3,1";
assert.equal(String(calculate(source, option)), "V1 M4 V7");
console.log("draft-pleats: public example OK");
