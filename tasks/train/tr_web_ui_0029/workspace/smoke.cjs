'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./domino-printer.js');
const source = [];
const option = "any";
assert.equal(String(calculate(source, option)), "36");
console.log("domino-printer: public example OK");
