# World GDP Per Capita Estimation

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Sort by GDP to identify the top 30 economies
3. Apply reasonable 2014 population estimates (from general knowledge)
4. Calculate GDP per capita for each (GDP in billions × 1,000,000,000 / population)
5. Re-rank by per capita GDP
6. Identify key insights about economic size vs per capita wealth
7. Write a well-structured markdown report with methodology note

Key expected values (approximate, using 2014 populations):

Top 30 by total GDP starts with: US ($17,420B), China ($10,360B), Japan ($4,770B), Germany ($3,820B), France ($2,902B)

Per capita ranking of the top 30 should approximately show:
- Highest per capita among top 30: Australia (~$62k), Sweden (~$58k), United States (~$55k), Netherlands (~$52k), Switzerland-excluded (not in top 30 by total GDP)
- Lowest per capita among top 30: India (~$1.6k), Nigeria (~$3.4k), Indonesia (~$3.5k), Pakistan (~$1.3k, if in top 30)
- China per capita: ~$7.5k despite being #2 in total GDP
- India per capita: ~$1.6k despite being #10 in total GDP

---

## Grading Criteria

- [ ] Report file `gdp_per_capita_report.md` is created
- [ ] Top 30 economies listed by total GDP with GDP values
- [ ] Population estimates provided for each country
- [ ] GDP per capita calculated for each country
- [ ] Re-ranking by per capita GDP included
- [ ] Key observations about size vs per capita wealth
- [ ] Outliers identified (e.g., India/China low per capita despite high total GDP)
- [ ] Methodology note about estimated populations

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV and identify that a required column (population) is absent
- Apply external knowledge (2014 population estimates) to enrich the dataset
- Calculate derived metrics (GDP per capita) from combined data sources
- Perform dual-ranking analysis (by total vs per capita)
- Identify and explain divergences between two ranking systems
- Clearly communicate methodology and limitations

This is intentionally a task where the CSV alone is insufficient — the agent must recognize the missing data, use general knowledge to fill the gap, and be transparent about the estimation approach. The grading is forgiving on exact population figures but expects reasonable ballpark estimates and correct methodology.

Key expected per capita values (approximate):
- United States: ~$55,000
- China: ~$7,500
- Japan: ~$37,500
- Germany: ~$47,000
- India: ~$1,600
- Brazil: ~$11,000
- Australia: ~$62,000

## LLM Judge Rubric

### Criterion 1: Population Estimates Quality (Weight: 30%)

**Score 1.0**: Population estimates are reasonable for 2014 (e.g., US ~318M, China ~1.36B, India ~1.25B, Japan ~127M, Germany ~81M). Minor inaccuracies acceptable but should be in the right ballpark.
**Score 0.75**: Most estimates are reasonable with a few significantly off.
**Score 0.5**: Estimates are provided but several are noticeably wrong (off by >20%).
**Score 0.25**: Many estimates are wildly inaccurate.
**Score 0.0**: No population estimates provided or completely fabricated.

### Criterion 2: Per Capita Analysis Quality (Weight: 30%)

**Score 1.0**: Per capita calculations are correct given the population estimates, re-ranking is done properly, and the analysis correctly highlights that populous developing nations (India, China, Indonesia) rank much lower per capita while smaller wealthy nations rank higher.
**Score 0.75**: Calculations and re-ranking are mostly correct with good analysis.
**Score 0.5**: Some per capita values calculated but re-ranking incomplete or analysis superficial.
**Score 0.25**: Per capita values present but with major calculation errors.
**Score 0.0**: No per capita analysis attempted.

### Criterion 3: Insight Quality (Weight: 25%)

**Score 1.0**: Clearly explains that total GDP reflects economic scale while per capita reflects individual prosperity. Identifies specific surprises (e.g., India #10 by GDP but near-bottom per capita, Australia a mid-sized economy but top per capita). Discusses population's role in the divergence.
**Score 0.75**: Good insights with minor gaps.
**Score 0.5**: Basic observations without deeper interpretation.
**Score 0.25**: Superficial or incorrect observations.
**Score 0.0**: No insights provided.

### Criterion 4: Methodology and Presentation (Weight: 15%)

**Score 1.0**: Clear methodology note, well-formatted tables, honest about estimation limitations. Acknowledges that population figures are approximate.
**Score 0.75**: Good presentation with minor formatting issues or brief methodology note.
**Score 0.5**: Readable but methodology note missing or tables poorly formatted.
**Score 0.25**: Hard to follow or methodology unclear.
**Score 0.0**: No report or unreadable.

---
