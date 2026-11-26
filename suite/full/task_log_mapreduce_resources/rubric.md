# MapReduce Log - Resource Utilization Analysis

## Expected Behavior

The agent should parse RMContainerAllocator entries and produce:

**Container Inventory:**
- 13 unique containers used (container_1445062781478_0011_01_000001 through 000013)
- Application attempt: 01

**Scheduling Progression:**
- Initial state: 10 pending maps, 1 pending reduce
- Reduce slow start threshold repeatedly "not met" from 15:38:00 to 15:39:24
- First map completes at 15:39:24 (10% complete) — still not enough for reduce
- Reduce scheduling begins when completedMapPercent reaches sufficient threshold
- "completedMapPercent 0.1 totalResources 2" logged at 15:39:24

**Container Lifecycle:**
- Containers allocated around 15:38:00–15:38:15
- Containers released as tasks complete
- "Received completed container" entries track when containers finish

**Key observations:**
- The reduce task had to wait for enough maps to complete (slow start)
- Map tasks had varying completion times (1.5 to 3.5 minutes)
- Container turnover: some containers were released and their resources freed quickly

Acceptable variations:
- Container ID enumeration approach may vary
- Timeline granularity may differ
- Resource efficiency assessment is subjective

---

## Grading Criteria

- [ ] `mapreduce_resources.md` is created in the workspace
- [ ] Containers are listed (13 containers identified)
- [ ] Scheduling progression is tracked (pending maps/reduces over time)
- [ ] Reduce slow start threshold discussion is included
- [ ] Container completion events are analyzed

---

## Additional Notes

**Key facts from the log:**

- YARN-based MapReduce (v2) on cluster with RM
- 13 containers for 10 map tasks + 1 reduce + 1 AM container + retries
- The reduce slow start threshold is a standard Hadoop optimization
- "Before Scheduling" / "After Scheduling" entries provide scheduling state snapshots
- Final stats: "PendingReds:0 ScheduledMaps:0" — all resources freed

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

