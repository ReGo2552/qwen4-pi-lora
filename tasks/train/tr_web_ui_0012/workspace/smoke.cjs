'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./stencil-cut.js');
const source = "a(b)c";
const option = "1";
assert.equal(String(calculate(source, option)), "b");
console.log("stencil-cut: public example OK");
