'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./cue-acrostic.js');
const source = "boat\npost";
const option = "2";
assert.equal(String(calculate(source, option)), "oo");
console.log("cue-acrostic: public example OK");
