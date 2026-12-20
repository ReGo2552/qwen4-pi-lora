'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./offset-registration.js');
const source = [];
const option = "1,0";
assert.equal(String(calculate(source, option)), "0");
console.log("offset-registration: public example OK");
