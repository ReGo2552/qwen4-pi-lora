'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./studio-hub.js');
const source = [];
const option = "first";
assert.equal(String(calculate(source, option)), "idle");
console.log("studio-hub: public example OK");
