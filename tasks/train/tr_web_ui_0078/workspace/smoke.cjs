'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./curve-sampler.js');
const source = "0";
const option = "50";
assert.equal(String(calculate(source, option)), "0.0%");
console.log("curve-sampler: public example OK");
