# STREAM-124 started:verify97090 and isolate transpose I/O costs

UTC: 2026-12-18T11:16:37.078337+00:00. Agent: Codex.

Read README, board and STREAM-123 handoff. Verify only notified97090. Preserve all component regressions and zero-allocation kernel results;do not transfer mixed totals into full encoding forecasts. Next isolate shared in-place transpose read/conversion,local layout,write/conversion and2:1 shuffle costs at representative noncontiguous tile shapes. Keep production timing instrumentation disabled by default and reuse bounded CPU-only allocation;both backend integration already passed97090 and arithmetic behavior will remain unchanged. No full encoding or other-job monitoring.
