'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./idlers.js');
const source = "12";
const option = "12";
assert.equal(String(calculate(source, option)), "-120.0 rpm");
console.log("idlers: public example OK");
