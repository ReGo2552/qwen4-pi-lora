# export_trace

Replay a *declarative* module export manifest; do not import user code. bind/hide update a name’s presence. An explicit set list, append or extend changes the stored __all__ (append/extend create an empty list if no explicit list exists). drop_all removes only the explicit manifest. If __all__ exists, preserve its ordered names including duplicates and unresolved names, and report missing per occurrence. Otherwise export bound names not starting with underscore in lexical order. Return {names,missing}.

## Local invocation

The first stage is in binding_events.jq; star_names.jq computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' export_trace_regressions.json | sh export_trace.sh --records
sh export_trace.sh --catalog export_trace_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
