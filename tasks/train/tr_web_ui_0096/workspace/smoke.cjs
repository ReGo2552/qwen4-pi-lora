'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./audio-blocks.js');
const source = "10";
const option = "4";
assert.equal(String(calculate(source, option)), "2:2:2");
console.log("audio-blocks: public example OK");
