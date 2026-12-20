'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./memory-turn.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "- / -");
console.log("memory-turn: public example OK");
