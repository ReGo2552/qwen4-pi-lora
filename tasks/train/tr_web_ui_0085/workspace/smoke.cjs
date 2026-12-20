'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./screen-beat.js');
const source = "90";
const option = "70";
assert.equal(String(calculate(source, option)), "1.270 mm");
console.log("screen-beat: public example OK");
