'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./model-lift.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "1/shut/0");
assert.equal(String(calculate([["open", ""], ["ring", ""], ["close", ""], ["move", "3"]], "")), "3/shut/1");
console.log("model-lift: public example OK");
