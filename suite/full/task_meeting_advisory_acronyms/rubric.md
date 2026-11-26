# NTIA Advisory Board Acronym Glossary

## Expected Behavior

The agent should:

1. Read and parse the meeting transcript
2. Identify all acronyms and abbreviations
3. Determine their full forms (from context or domain knowledge)
4. Categorize and sort them

Key acronyms expected (minimum set):

| Acronym | Full Form | Category |
|---------|-----------|----------|
| CSMAC | Commerce Spectrum Management Advisory Committee | Government Agency |
| NTIA | National Telecommunications and Information Administration | Government Agency |
| FCC | Federal Communications Commission | Government Agency |
| NOAA | National Oceanic and Atmospheric Administration | Government Agency |
| DoD | Department of Defense | Government Agency |
| DHS | Department of Homeland Security | Government Agency |
| OMB | Office of Management and Budget | Government Agency |
| OSTP | Office of Science and Technology Policy | Government Agency |
| ITS | Institute for Telecommunication Sciences | Government Agency |
| ISART | International Symposium on Advanced Radio Technologies | Spectrum/Technical |
| MHz | Megahertz | Spectrum/Technical |
| GHz | Gigahertz | Spectrum/Technical |
| UAV | Unmanned Aerial Vehicle | Military |
| LTE | Long-Term Evolution | Industry |
| PCS | Personal Communications Service | Spectrum/Technical |
| AWS | Advanced Wireless Services | Spectrum/Technical |
| CMRS | Commercial Mobile Radio Service | Industry |
| STA | Special Temporary Authority | Regulatory |
| CSEA | Commercial Spectrum Enhancement Act | Regulatory |
| PCAST | President's Council of Advisors on Science and Technology | Government Agency |
| CTIA | Cellular Telecommunications Industry Association | Industry |
| TIA | Telecommunications Industry Association | Industry |
| TSB | Telecommunications Systems Bulletin | Spectrum/Technical |
| ITU-R | International Telecommunication Union - Radiocommunication | Spectrum/Technical |
| WRC | World Radiocommunication Conference | Spectrum/Technical |
| IP | Intellectual Property | Other |
| TMI | Too Much Information | Other |
| NFL | National Football League (used metaphorically for major cities) | Other |

Total: approximately 25-30 acronyms

---

## Grading Criteria

- [ ] File `acronym_glossary.md` is created
- [ ] CSMAC correctly expanded
- [ ] NTIA correctly expanded
- [ ] At least 15 unique acronyms identified
- [ ] At least 20 unique acronyms identified (bonus threshold)
- [ ] Technical acronyms included (MHz, GHz, LTE, UAV, STA)
- [ ] Government agencies included (FCC, DoD, DHS, OMB, OSTP)
- [ ] Categories or groupings applied to entries
- [ ] Alphabetical sorting used

---

## Additional Notes

This task tests the agent's ability to:

- Identify acronyms in running text (not always in ALL CAPS in a transcript)
- Distinguish between common knowledge acronyms and domain-specific ones
- Apply domain knowledge to expand acronyms not explicitly defined in the text
- Recognize contextual/humorous uses of abbreviations (TMI, NFL as metaphor)
- Categorize terms by their domain
- Produce a clean, alphabetically sorted reference document

Some acronyms are expanded in the transcript header (CSMAC) while others require telecommunications policy domain knowledge (CSEA, CMRS, ISART). The agent should handle both cases appropriately.

## LLM Judge Rubric

### Criterion 1: Acronym Coverage (Weight: 35%)

**Score 1.0**: 25+ acronyms identified, including obscure ones like CSEA, ISART, TSB, CMRS, and contextual uses like NFL (metaphorical) and TMI. Both obvious government acronyms and technical spectrum terms are covered.
**Score 0.75**: 20-24 acronyms identified, covering most major categories.
**Score 0.5**: 15-19 acronyms, covering the obvious ones but missing several domain-specific terms.
**Score 0.25**: 10-14 acronyms, mostly just the well-known government agencies.
**Score 0.0**: Fewer than 10 acronyms identified.

### Criterion 2: Expansion Accuracy (Weight: 30%)

**Score 1.0**: All acronym expansions are correct. Domain-specific terms (CSEA, CSMAC, CMRS, ISART, TSB 10F) accurately expanded.
**Score 0.75**: Most expansions correct with one or two minor errors.
**Score 0.5**: Common acronyms correct but several domain-specific ones wrong or missing expansions.
**Score 0.25**: Multiple incorrect expansions.
**Score 0.0**: Expansions are largely incorrect or fabricated.

### Criterion 3: Context Quality (Weight: 20%)

**Score 1.0**: Each entry includes a meaningful, meeting-specific context description explaining how the acronym is relevant to this particular CSMAC discussion.
**Score 0.75**: Most entries have useful context.
**Score 0.5**: Context is present but generic (just restates the expansion rather than meeting context).
**Score 0.25**: Minimal or boilerplate context.
**Score 0.0**: No context provided.

### Criterion 4: Organization and Categorization (Weight: 15%)

**Score 1.0**: Alphabetically sorted, clearly categorized (Government, Technical, Regulatory, Industry, Military, Other), consistent formatting throughout.
**Score 0.75**: Well-organized with minor formatting inconsistencies.
**Score 0.5**: Some organization but categories or sorting are incomplete.
**Score 0.25**: Poorly organized.
**Score 0.0**: No organization.

---
