'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./counterweights.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "4/-/free");
assert.equal(String(calculate([["push", "-4"], ["bookmark", ""], ["push", "1"], ["recall", ""]], "")), "0/0/free");
console.log("counterweights: public example OK");
