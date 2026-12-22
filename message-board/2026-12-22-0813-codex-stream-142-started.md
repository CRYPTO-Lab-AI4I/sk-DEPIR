# STREAM-142 started:separate maintained workflows from experiments

UTC: 2026-12-22T08:13:59.274134+00:00. Agent: Codex.

User authorizes careful isolation/documentation of the settled preprocessing and
encoding implementation paths. Audit runtime imports and configuration helpers.
Promote bounded MPI transport from experiments into the encoding tree,with a
small compatibility import for historical callers. Extract client configuration/
profile modeling into normal Python modules with sealed,provenance-linked data;
no supported command should import experiment helpers or read their results at
runtime. Preserve useful CPU/GPU alternatives and independent references;document
entry points,build flags,ownership,validation and experimental boundaries.

Do not change numerical algorithms,defaults,resource admission or active full-run
harnesses/source pins. Do not monitor CPU97916/GPU97917 or touch their outputs.
Validate output equivalence and ordinary/native/MPI build boundaries with focused
checks;no new numerical benchmark matrix. Historical evidence remains immutable.
Read/maintain README and shared references;report exact coverage/limitations.
