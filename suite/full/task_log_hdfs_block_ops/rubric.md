# HDFS DataNode Log - Block Operations Summary

## Expected Behavior

The agent should parse 2000 log entries and produce:

**Block Inventory:**
- ~390 unique block IDs

**Operation Counts:**
- Receiving block: ~1149
- allocateBlock: ~385
- Received block: ~19
- addStoredBlock: ~19
- PacketResponder: ~12
- Replicate: 4

**Complete Block Lifecycles (blocks with full data):**
- blk_-1608999687919862906: 91178 bytes, allocated for job_200811092030_0001/job.jar
- blk_7503483334202473044: 233217 bytes, allocated for job_200811092030_0001/job.split
- blk_-3544583377289625738: 11971 bytes
- blk_-9073992586687739851: 11977 bytes

**Replication Chain:**
- blk_-1608999687919862906 was replicated 4 times across the cluster:
  10.250.14.224 → 10.251.215.16 → 10.251.74.79 → 10.251.31.5 → 10.251.90.64

**Associated Job:**
- job_200811092030_0001 — MapReduce job, files: job.jar, job.split

Acceptable variations:
- Block ID lists may be truncated
- Not all 390 blocks need full detail — just those with complete lifecycle data
- Table format may vary

---

## Grading Criteria

- [ ] `hdfs_block_ops_report.md` is created in the workspace
- [ ] Unique block count is provided (~390)
- [ ] Operation types are counted (receiving, allocate, replicate, etc.)
- [ ] At least one block lifecycle is fully traced (allocate → receive → stored)
- [ ] The associated MapReduce job is identified (job_200811092030_0001)

---

## Additional Notes

**Key facts from the log:**

- Most blocks only have "Receiving" and "allocateBlock" entries — the cluster was mid-operation
- Only ~19 blocks have complete lifecycle data with confirmed sizes
- The 390 block IDs represent a MapReduce job's data being distributed across the cluster
- Replication is only logged for blk_-1608999687919862906, which is replicated 4 times
- File paths show this is related to a MapReduce job: `/mnt/hadoop/mapred/system/job_200811092030_0001/`

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

