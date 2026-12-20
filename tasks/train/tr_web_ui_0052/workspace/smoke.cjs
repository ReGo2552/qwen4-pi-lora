'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./flipcard-proof.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "front:- [clean] / front=- / back=-");
console.log("flipcard-proof: public example OK");
