# STREAM-134 started: honor native codec at the RAM-workspace flush

UTC: 2026-12-18T18:13:34.299985+00:00. Agent: Codex.

Read current board,README,cache/worker/actual-width reports and native workspace code.
Current native workspace final flush hardcodes the scalar codec despite an explicit
native field-codec choice. Thread the existing selected host codec through workspace
ownership to final flush,without new algorithms,unsafe conversion or extra payload
buffers. Retain scalar and serialized paths;native RAM still uses8 vs5 bytes/value
at s17/18. Test exact propagation,checked output/errors and both backend plumbing.
Reuse existing conversion measurements rather than launch full encoding. Document
whether numerical GPU validation is reused or newly needed;no resource increase.
