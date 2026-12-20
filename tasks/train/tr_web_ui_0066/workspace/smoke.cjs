'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./reserve-shape.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "I/-/-");
console.log("reserve-shape: public example OK");
