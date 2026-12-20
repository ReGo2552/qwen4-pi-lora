'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./window-light.js');
const source = [];
const option = "A1";
assert.equal(String(calculate(source, option)), "6");
console.log("window-light: public example OK");
