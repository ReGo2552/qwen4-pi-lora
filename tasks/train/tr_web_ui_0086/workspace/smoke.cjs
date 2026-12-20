'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./frame-label.js');
const source = "0";
const option = "24";
assert.equal(String(calculate(source, option)), "00:00:00:00");
console.log("frame-label: public example OK");
