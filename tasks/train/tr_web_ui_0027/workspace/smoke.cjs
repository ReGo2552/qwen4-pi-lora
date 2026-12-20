'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./step-audition.js');
const source = [];
const option = "1";
assert.equal(String(calculate(source, option)), "on:- / off:- / tie:-");
console.log("step-audition: public example OK");
