'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./overtype-carriage.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "| insert");
console.log("overtype-carriage: public example OK");
