# stage_mode_index

The viewer consumes a supplied local git ls-files --stage -z listing; it never opens or changes a repository. Each record is mode SP object SP stage TAB path NUL, and literal tabs may occur in path. For each distinct path sort by name and select stage 0 if present, otherwise precisely the requested base=1, ours=2 or theirs=3; unavailable means null. Return path, sorted numeric stages, and either null or [object,kind] where 100644=file, 100755=exec, 120000=link, 160000=gitlink. Do not silently substitute the last row.

## Local invocation

The first stage is in index_listing.jq; mode_choice.jq computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' stage_mode_index_regressions.json | sh stage_mode_index.sh --records
sh stage_mode_index.sh --catalog stage_mode_index_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
