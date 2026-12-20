'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./drum-euclid.js');
const source = "4";
const option = "4";
assert.equal(String(calculate(source, option)), "xxxx");
console.log("drum-euclid: public example OK");
