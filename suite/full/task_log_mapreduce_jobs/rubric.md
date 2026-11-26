# MapReduce Log - Job Completion Summary

## Expected Behavior

The agent should parse 1282 log entries and produce:

**Job Identification:**
- Job ID: job_1445062781478_0011
- Application Attempt: appattempt_1445062781478_0011_000001
- Job type: pagerank (visible in history file path)
- User: msrabi

**Configuration:**
- OutputCommitter: FileOutputCommitter
- File system: hdfs://msra-sa-41:9000
- API: mapred newApiCommitter

**Task Summary:**
- 10 map tasks (m_000000 through m_000009), plus 2 retries (m_000006_1, m_000007_1)
- 1 reduce task (r_000000)
- All 11 tasks completed successfully (10 map + 1 reduce)
- Total of 12 map task attempts, 1 reduce task attempt

**Timeline:**
- Job start: 15:37:56
- First map completion: 15:39:24 (m_000009)
- Last map completion: 15:41:25 (m_000006)
- Reduce completion: 15:42:46 (r_000000)
- Job finish: ~15:42:47

**Duration:** ~5 minutes (15:37:56 to 15:42:47)

**Final Status:** SUCCEEDED

Acceptable variations:
- Timeline formatting may differ
- Duration calculation approach may vary
- Task numbering notation may differ

---

## Grading Criteria

- [ ] `job_completion_report.md` is created in the workspace
- [ ] Job ID (job_1445062781478_0011) is identified
- [ ] Map and reduce task counts are correct (10 map tasks, 1 reduce task)
- [ ] Job duration is calculated (~5 minutes)
- [ ] Final status is identified as SUCCEEDED

---

## Additional Notes

**Key facts from the log:**

- Single MapReduce job: a pagerank computation by user "msrabi"
- YARN-based (v2 MapReduce) on a cluster with namenode msra-sa-41
- 12 map task attempts for 10 map tasks (m_000006 and m_000007 each had retries)
- The job history file confirms SUCCEEDED status with 10 maps and 1 reduce
- October 17, 2015
- Container allocation visible: 13 unique containers used

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

