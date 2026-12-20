'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./acetate-overlays.js');
const source = "0";
const option = "20";
assert.equal(String(calculate(source, option)), "20.0% blocked");
console.log("acetate-overlays: public example OK");
