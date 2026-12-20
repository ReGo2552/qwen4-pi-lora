import {readFileSync} from 'node:fs';
import {report} from './mainline-features.mjs';

function options(argv) {
  let repo=null;
  let batch=false;
  let pretty=false;
  let positional=false;
  for (const value of argv) {
    if (!positional && value === '--') {
      positional=true;
      continue;
    }
    if (!positional && value === '--batch') {
      batch=true;
      continue;
    }
    if (!positional && value === '--pretty') {
      pretty=true;
      continue;
    }
    if (!positional && value.startsWith('--')) throw new Error('unrecognized CLI option: '+value);
    if (repo!==null) throw new Error('one repository path is required');
    repo=value;
  }
  if (!repo) throw new Error('one repository path is required');
  return {repo,batch,pretty};
}

function record(value) {
  if (value===null || typeof value!=='object' || Array.isArray(value)) {
    throw new TypeError('each query must be a JSON object');
  }
  return value;
}

function main(argv) {
  if (argv.length===1 && argv[0]==='--help') {
    console.log('inspect [--batch] [--pretty] [--] REPO');
    console.log('Read one JSON query, or a JSON array of queries when --batch is enabled.');
    return;
  }
  const {repo,batch,pretty}=options(argv);
  const input=JSON.parse(readFileSync(0,'utf8'));
  let output;
  if (batch) {
    if (!Array.isArray(input)) throw new TypeError('expected a JSON array with --batch');
    output=input.map(q=>report(repo,record(q)));
  } else output=report(repo,record(input));
  console.log(JSON.stringify(output,null,pretty?2:undefined));
}

try {
  main(process.argv.slice(2));
} catch(err) {
  console.error(err.message);
  process.exitCode=2;
}
