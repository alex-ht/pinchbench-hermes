# MapReduce Log - Job Timeline Visualization

## Expected Behavior

The agent should produce a timeline like:

**Phase Breakdown:**
| Phase | Start | End | Duration |
|---|---|---|---|
| Initialization | 15:37:56 | 15:38:00 | ~4s |
| Map Phase | 15:38:00 | 15:41:25 | ~3m 25s |
| Reduce Phase | 15:39:24 | 15:42:46 | ~3m 22s |
| Cleanup | 15:42:46 | 15:42:47 | ~1s |
| **Total** | **15:37:56** | **15:42:47** | **~4m 51s** |

**Key Events:**
- 15:37:56 — MRAppMaster created
- 15:37:57 — OutputCommitter set (FileOutputCommitter)
- 15:38:00 — Container allocation begins (10 maps pending, 1 reduce pending)
- 15:39:24 — First map completes (m_000009), Num completed: 1
- 15:40:28–15:40:52 — Rapid map completions (tasks 2-8)
- 15:40:45 — WARN: Block I/O error (ResponseProcessor, DataStreamer)
- 15:41:12 — m_000007 completes (retry attempt)
- 15:41:25 — m_000006 completes (retry attempt, last map)
- 15:42:46 — r_000000 completes, Num completed: 11
- 15:42:46 — Job transitions to SUCCEEDED
- 15:42:47 — Final stats logged

**Concurrency:**
- Peak: up to 10 map tasks running simultaneously
- After 15:39:24, concurrency decreases as maps complete

Acceptable variations:
- ASCII visualization style will vary
- Not every log entry needs to be in the timeline — major events are sufficient
- Phase definitions may differ slightly

---

## Grading Criteria

- [ ] `mapreduce_timeline.md` is created in the workspace
- [ ] Events are listed chronologically with timestamps
- [ ] Phases are identified (init, map, reduce, completion)
- [ ] A visual or structured timeline/gantt is attempted
- [ ] Key events (first map completion, errors, job success) are highlighted

---

## Additional Notes

**Key facts from the log:**

- Total job duration: ~4 minutes 51 seconds
- Map phase and reduce phase overlap — reduce starts while maps are still running
- The reduce "slow start" threshold meant the reduce task didn't get scheduled immediately
- Two map task retries (m_000006, m_000007) extended the map phase by about 35 seconds
- 1282 log entries total, but only ~50 represent major state transitions

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

