# theme_icon_lookup

Fix the local icon-theme chooser. For a Fixed directory the supported interval is [s,s], for Scalable [min,max], and for Threshold [s-threshold,s+threshold], inclusive. Within the first theme in depth-first inheritance order that has any available icon, choose the directory closest to size by interval distance, with original directory order as tie-break. Do not mix the distances of different themes. Resolve inheritance cycles by visiting each theme once. Return [theme,id,distance], or null.

## Local invocation

The first stage is in directory_intervals.jq; theme_walk.jq computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' theme_icon_lookup_regressions.json | sh theme_icon_lookup.sh --records
sh theme_icon_lookup.sh --catalog theme_icon_lookup_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
