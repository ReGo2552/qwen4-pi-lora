'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./interval-shutter.js');
const source = "100";
const option = "50";
assert.equal(String(calculate(source, option)), "idle 25 ms");
console.log("interval-shutter: public example OK");
