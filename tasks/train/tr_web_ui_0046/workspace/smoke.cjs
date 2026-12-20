'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./bead-gravity.js');
const source = [];
const option = "down";
assert.equal(String(calculate(source, option)), "empty");
console.log("bead-gravity: public example OK");
