# Tampa City Council – List Motions and Vote Outcomes

## Expected Behavior

The agent should identify all motions and votes, extract who moved and seconded, note voice and roll call votes, and identify dissenting votes/recusals (Carlson abstaining on item 12, Carlson and Clendenin voting no on items 14/15, Carlson voting no on item 25).

Key votes: minutes adoption (Miranda/Maniscalco), item 12 (Carlson abstain), items 14/15 Rome Yard (5-2), item 19 rezoning (unanimous), item 22 Veterans Committee (continued to April 16), item 23 capacity fees (first reading), item 25 (6-1 Carlson no), items 26-28 (reconsidered, moved to April 16).

Council members: Alan Clendenin (Chair), Charlie Miranda, Guido Maniscalco, Lynn Hurtak, Naya Young, Luis Viera, Bill Carlson.

---

## Grading Criteria

- [ ] Report file `votes_report.md` is created
- [ ] Minutes adoption vote identified (Miranda moved, Maniscalco seconded)
- [ ] Item 12 correctly notes Carlson abstaining
- [ ] Items 14/15 roll call vote captured (5-2, Carlson and Clendenin voting no)
- [ ] Item 19 rezoning vote captured as unanimous
- [ ] Item 22 Veterans Committee continuance to April 16 noted
- [ ] Item 23 water/wastewater capacity fee first reading captured
- [ ] Item 25 resolution captured with Carlson voting no (6-1)
- [ ] Items 26-28 reconsideration and rescheduling captured
- [ ] Summary count of total votes included

---

## LLM Judge Rubric

### Criterion 1: Vote Identification Completeness (Weight: 40%)
**Score 1.0**: Identifies 20+ distinct votes. **Score 0.75**: 15-19. **Score 0.5**: 10-14. **Score 0.0**: None.

### Criterion 2: Vote Detail Accuracy (Weight: 30%)
**Score 1.0**: Correct movers, seconders, results. Dissents/abstentions captured. **Score 0.5**: Some wrong. **Score 0.0**: Mostly wrong.

### Criterion 3: Organization (Weight: 15%)
**Score 1.0**: Chronological, clear. **Score 0.5**: Poorly organized. **Score 0.0**: Unreadable.

### Criterion 4: Summary (Weight: 15%)
**Score 1.0**: Accurate totals. **Score 0.5**: Present but inaccurate. **Score 0.0**: None.
