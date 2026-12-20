'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./perforation-copy.js');
const source = "x.x";
const option = "x.x";
assert.equal(String(calculate(source, option)), "...");
console.log("perforation-copy: public example OK");
