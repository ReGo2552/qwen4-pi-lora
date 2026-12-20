'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./rolling-stamp.js');
const source = "abc";
const option = "0,3";
assert.equal(String(calculate(source, option)), "abc");
console.log("rolling-stamp: public example OK");
