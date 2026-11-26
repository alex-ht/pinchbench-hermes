# HDFS DataNode Log - Storage and Capacity Analysis

## Expected Behavior

The agent should parse the log and calculate:

**Confirmed Block Sizes:**
- blk_-1608999687919862906: 91,178 bytes (received by 3+ nodes)
- blk_7503483334202473044: 233,217 bytes (received by 3 nodes)
- blk_-3544583377289625738: 11,971 bytes (received by 3 nodes)
- blk_-9073992586687739851: 11,977 bytes (received by 3 nodes)

**Block Size Statistics:**
- Min: 11,971 bytes (~12 KB)
- Max: 233,217 bytes (~228 KB)
- Mean: ~87,086 bytes (~85 KB)
- Total confirmed data: ~348,343 bytes per replica

**Replication Factor:**
- Each confirmed block is received by 3 nodes → replication factor of 3
- This is standard HDFS default replication

**Storage Path:**
- `/mnt/hadoop/mapred/system/job_200811092030_0001/` — MapReduce job staging directory
- Files: job.jar, job.split

**Capacity Planning:**
- ~28 seconds of activity produced ~390 block allocations
- If each block averages ~85 KB with replication factor 3, that's ~100 MB/minute raw storage
- 1 hour estimate: ~6 GB (rough)

Acceptable variations:
- Capacity estimates will be very rough given limited confirmed sizes
- Approaches to extrapolation will differ
- Statistics should be based on confirmed sizes only

---

## Grading Criteria

- [ ] `hdfs_storage_report.md` is created in the workspace
- [ ] Known block sizes are listed (91178, 233217, 11971, 11977)
- [ ] Block size statistics are calculated (min, max, mean)
- [ ] Replication factor is identified (3)
- [ ] Storage paths are extracted from the log

---

## Additional Notes

**Key facts from the log:**

- Only 4 unique block sizes are confirmed in the log (from PacketResponder "Received" entries)
- 390 blocks were allocated but only ~19 receive confirmations appear in the log window
- Standard HDFS replication factor is 3, which matches the 3 receive confirmations per block
- The addStoredBlock entries (19) update the NameSystem's block map
- Storage is under `/mnt/hadoop/mapred/system/` — standard MapReduce staging directory

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

