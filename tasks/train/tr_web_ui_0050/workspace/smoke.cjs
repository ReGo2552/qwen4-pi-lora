'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./stamp-sieves.js');
const source = [];
const option = "1,1";
assert.equal(String(calculate(source, option)), "periodic");
console.log("stamp-sieves: public example OK");
