'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./concert-pitch.js');
const source = "440";
const option = "440";
assert.equal(String(calculate(source, option)), "69 / +0 ct");
console.log("concert-pitch: public example OK");
