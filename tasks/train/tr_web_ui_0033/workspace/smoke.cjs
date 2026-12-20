'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./paper-maze.js');
const source = [];
const option = "plain";
assert.equal(String(calculate(source, option)), "20");
console.log("paper-maze: public example OK");
