# font-exclusions

Use the bundled Bash runner when working outside the filters directory.
It resolves the jq library relative to its own location, not the current directory.

## Input modes

- Standard input: send one JSON value or a sequence of values.
- Batch file: pass `--file "data folder/records.jsonl" --lines` for line-delimited output.
- Standard output contains JSON only; diagnostics are written to standard error.

## Local examples

Run `bash examples.sh` to exercise the contract with two concrete inputs.
See `font-exclusions.jq` for the transformation and `lib/command.sh` for file handling.
Use `jq --version` to check the local interpreter; no packages or network services are needed.
