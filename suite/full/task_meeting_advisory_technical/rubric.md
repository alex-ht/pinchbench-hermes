# NTIA Advisory Board Technical Discussions

## Expected Behavior

The agent should:

1. Read and parse the meeting transcript
2. Extract all technical topics discussed
3. Map topics to the five proposed working groups
4. Capture the technical parameter debate

Key technical topics expected:

- **Weather satellite receivers (1695-1710 MHz)**: Exclusion areas around receivers, potential to narrow them with better commercial environment modeling (Working Group 1, co-chair: Yvonne Navarro/NOAA, NTIA rep: Ed Drocella)
- **Law enforcement surveillance**: Wideband receivers, nationwide authorization, three-step transition plan (exit 1755-1780 first, then compress, then leave band) (Working Group 2, co-chair from DHS/Justice, NTIA reps: Rich Orsulak, Scott Jackson)
- **Satellite control uplinks**: Cannot be relocated short-term, interference problem is into industry (not from industry), need regulatory construct for protection (Working Group 3)
- **Electronic warfare training**: Military needs to train against commercial technology (cell phones used as triggers by adversaries), requires guaranteed access (Working Group 3)
- **Tactical Radio Relay and Fixed Microwave**: Prior experience from 1710-1755 relocation, exclusion areas around permanent sites can be narrowed, Gary Patrick involved (Working Group 4)
- **Airborne operations (UAVs, precision-guided munitions, air combat training, telemetry)**: Biggest challenge, high-power airborne emitters vs ground receivers, T-Mobile/CTIA STA for measurements (Working Group 5, John Hunter from DoD)
- **Commercial deployment parameters debate**: Rush/Warren/Kahn/Calabrese discuss need for uniform parameters (LTE standards, macrocells vs small cells, power levels) as common input to all working groups

---

## Grading Criteria

- [ ] File `technical_discussions.md` is created
- [ ] Weather satellite exclusion areas topic covered (1695-1710 MHz)
- [ ] Law enforcement surveillance transition plan described (three-step process)
- [ ] Satellite uplink protection issue identified (interference direction noted)
- [ ] Electronic warfare training need mentioned
- [ ] Airborne operations identified as biggest challenge
- [ ] Five working groups listed with their scope
- [ ] T-Mobile/CTIA STA measurement request mentioned
- [ ] Commercial parameters debate captured (LTE, small cells, macrocells)

---

## Additional Notes

This task tests the agent's ability to:

- Extract and organize technical information from a policy-oriented discussion
- Correctly identify frequency bands and their associated federal uses
- Understand the directionality of interference problems (which system interferes with which)
- Map organizational structures (working groups) to technical problems
- Capture the nuanced debate about deployment parameters and why it matters for sharing analysis
- Identify specific named personnel and their roles in the technical process

The transcript mixes policy discussion with technical details. The agent must separate technical substance from political/procedural content while preserving important context about how the technical work will be organized.

## LLM Judge Rubric

### Criterion 1: Technical Accuracy (Weight: 35%)

**Score 1.0**: All technical topics accurately extracted with correct frequency bands, system descriptions, and interference dynamics. The direction of interference (e.g., satellite uplinks—interference is into industry, not from) is correctly noted.
**Score 0.75**: Most technical details correct with minor inaccuracies.
**Score 0.5**: General topics identified but technical details are vague or partially incorrect.
**Score 0.25**: Several technical errors or mischaracterizations.
**Score 0.0**: Technical content is largely incorrect.

### Criterion 2: Completeness of Technical Topics (Weight: 25%)

**Score 1.0**: All major technical topics covered: weather satellites, law enforcement surveillance, satellite uplinks, electronic warfare, tactical radio relay, fixed microwave, airborne operations, and the commercial parameters debate.
**Score 0.75**: Most topics covered with one or two omissions.
**Score 0.5**: Major topics covered but several secondary topics missing.
**Score 0.25**: Only two or three topics extracted.
**Score 0.0**: Minimal technical content extracted.

### Criterion 3: Working Group Mapping (Weight: 20%)

**Score 1.0**: All five working groups clearly described with their scope, assigned technical topics, named personnel (co-chairs, NTIA reps), and target completion dates (September for WG1, January for others).
**Score 0.75**: Working groups described with most details correct.
**Score 0.5**: Working groups mentioned but details are incomplete.
**Score 0.25**: Only partial working group information.
**Score 0.0**: No working group information.

### Criterion 4: Structure and Usefulness (Weight: 20%)

**Score 1.0**: Report is well-organized, each topic clearly delineated, easy to use as a reference. Technical challenges and proposed solutions are clearly separated.
**Score 0.75**: Good structure with minor organizational issues.
**Score 0.5**: Content present but poorly organized.
**Score 0.25**: Disorganized, hard to find specific topics.
**Score 0.0**: No meaningful structure.

---
