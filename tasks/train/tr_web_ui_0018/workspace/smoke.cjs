'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./pocket-lexicon.js');
const source = "mat dog";
const option = "cat";
assert.equal(String(calculate(source, option)), "mat");
console.log("pocket-lexicon: public example OK");
