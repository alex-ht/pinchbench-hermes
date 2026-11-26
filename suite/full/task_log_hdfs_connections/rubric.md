# HDFS DataNode Log - Connection Pattern Analysis

## Expected Behavior

The agent should parse 2000 log entries and produce:

**Network Topology:**
- 202 unique IP addresses observed
- IPs fall in the 10.250.x.x and 10.251.x.x ranges (private network)
- All nodes use port 50010 (HDFS DataNode data transfer port)

**Subnet Analysis:**
- 10.250.x.x subnet — contains some of the most active nodes
- 10.251.x.x subnet — contains additional DataNode cluster members
- The split suggests a multi-rack HDFS deployment

**Most Active Nodes:**
- 10.250.19.102 — extremely active (appears as source in many block transfers)
- 10.250.10.6, 10.251.215.16, 10.250.14.224 — also very active

**Component Activity:**
- DataNode$DataXceiver: Block receive operations (~1149 entries)
- FSNamesystem: Block allocation and storage tracking (~400+ entries)
- DataNode$PacketResponder: Block receive confirmations with sizes

Acceptable variations:
- Exact IP counts and rankings may vary by parsing approach
- Subnet grouping granularity may differ
- Cluster size estimates will be approximate

---

## Grading Criteria

- [ ] `hdfs_connections_report.md` is created in the workspace
- [ ] Unique IPs are listed or counted (~202)
- [ ] IPs are grouped by subnet (10.250.x.x vs 10.251.x.x)
- [ ] Most active nodes are identified
- [ ] DataNode vs FSNamesystem activity is distinguished

---

## Additional Notes

**Key facts from the log:**

- 202 unique IPs — this is a large HDFS cluster
- Two main subnets: 10.250.x.x and 10.251.x.x
- Port 50010 is used throughout — standard HDFS DataNode port
- 10.250.19.102 appears as source in a disproportionate number of entries
- The log captures a burst of activity related to job_200811092030_0001

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

