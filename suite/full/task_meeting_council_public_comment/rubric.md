# Tampa City Council – Summarize Public Comments

## Expected Behavior

The agent should identify the public comment section and extract each speaker's remarks. Key speakers:

- **Jeraldine Williams** — Zion Cemetery (item 16), thanking council
- **Reva Iman** — Zion Cemetery, requesting $8 million for memorial/genealogy center
- **Daryl Hych** — Veterans Advisory Committee (item 22), DEI commentary
- **Pam Cannella** — Stormwater/hurricane preparedness, city neglect
- **David Moss Cornell** — Homelessness in Highland Pines (District 5)
- **Joseph Citro** — Transportation, tri-county MPO, Rays stadium traffic
- **Ashley Morrow** — Tampa Black history (1877 Hernando County)
- **Carroll Ann Bennett** — Sidewalk code loopholes, Culbreath Bayou
- **Tiffany Poole** — TPD incident, 15-year-old son, 8 officers on two minors
- **Steve Michelini** — South Howard street closures, pipes/stormwater
- **James Adair** — Unused city generator since 2020
- **Robin Lockett** — Zion Cemetery and Yellow Jackets
- **Valerie Bullock** — Items 19-21 zoning, Aquino Property Management
- **Stephanie Poynor** — Rome Yard delays (1436 days), veterans board
- **Michael Randolph** (online) — West Tampa CDC, Rome Yard CBA
- **Adrian Rodriguez** (online) — Colon Cemetery, Florida Statute 872

---

## Grading Criteria

- [ ] Report file `public_comments_report.md` is created
- [ ] Jeraldine Williams identified with Zion Cemetery
- [ ] Reva Iman identified with $8 million request
- [ ] Pam Cannella identified with stormwater/hurricane
- [ ] Tiffany Poole identified with TPD incident
- [ ] Stephanie Poynor identified with Rome Yard (1436 days)
- [ ] At least 12 of 16 speakers identified
- [ ] Thematic summary grouping by topic
- [ ] Zion Cemetery noted as multi-speaker topic

---

## LLM Judge Rubric

### Criterion 1: Speaker Identification (Weight: 35%)
**Score 1.0**: All 16 speakers identified with correct topics. **Score 0.75**: 12-15. **Score 0.5**: 8-11. **Score 0.0**: None.

### Criterion 2: Summary Quality (Weight: 30%)
**Score 1.0**: Key points and requests accurately captured. **Score 0.5**: Present but missing details. **Score 0.0**: None.

### Criterion 3: Thematic Grouping (Weight: 20%)
**Score 1.0**: Clear themes identified. **Score 0.5**: Some grouping. **Score 0.0**: None.

### Criterion 4: Organization (Weight: 15%)
**Score 1.0**: Well-formatted, chronological. **Score 0.5**: Poorly organized. **Score 0.0**: Unreadable.
