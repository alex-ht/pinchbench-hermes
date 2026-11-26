# US Pension Fund Risk Assessment

## Expected Behavior

The agent should:

1. Parse the CSV, clean formatting, and compute the deferred-to-payee ratio per state
2. Rank by ratio: DC (~5.69), NJ (~1.07), AK (~0.99), ND (~0.99), UT (~0.88) lead
3. Calculate concentration: top 5 states (OH, PA, FL, MI, CA) account for ~38% of total; top 10 ~55%
4. Find district hotspots: IN-1 ($99.2M), MI-5 ($97.8M), OH-13 ($111.2M), PA-7 ($72.0M), WV-1 ($67.4M)
5. Classify states into risk tiers based on the ratio thresholds
6. DC is a major outlier with ratio ~5.69 (544 payees, 3,093 deferred)
7. High-risk tier includes: DC, NJ, AK, ND, UT, CA, NY, CO, CT, HI (ratio > 0.75)

Key expected values:

- DC deferred-to-payee ratio: ~5.69 (highest by far)
- NJ ratio: ~1.07 (only state > 1.0 besides DC)
- Top district by amount: OH-13 (~$111.2M)
- Top 5 concentration: ~38% of total $5.71B
- National average ratio: ~0.55
- High-risk states (ratio > 0.75): approximately 10 states

---

## Grading Criteria

- [ ] Report file `pension_risk_report.md` is created
- [ ] Deferred-to-payee ratio calculated and top 10 states ranked
- [ ] DC identified as highest ratio (~5.69)
- [ ] NJ identified as second-highest ratio (~1.07)
- [ ] Concentration risk calculated (top 5 and top 10 percentages)
- [ ] District-level hotspots identified
- [ ] OH-13 identified as a top district (~$111M)
- [ ] Risk tier classification with state counts
- [ ] High-risk tier states listed
- [ ] Summary with risk assessment and recommendations

---

## Additional Notes

This task tests the agent's ability to:

- Compute and interpret ratio metrics for risk assessment
- Analyze data at multiple granularity levels (national, state, district)
- Build a classification framework from quantitative thresholds
- Identify outliers and explain their significance
- Synthesize quantitative findings into qualitative risk assessments
- Handle edge cases (DC as a non-state, territories with tiny counts, zero-value entries)

The deferred-to-payee ratio is a proxy for future obligation growth. DC's extreme ratio (5.69) reflects its unique role as a federal employment hub where many workers are vested but relocated before retirement. A strong response will note this contextual nuance.

## LLM Judge Rubric

### Criterion 1: Risk Metric Accuracy (Weight: 30%)

**Score 1.0**: Deferred-to-payee ratios are correctly calculated, DC identified as extreme outlier (~5.69), NJ as second (~1.07), and the national average (~0.55) is noted. Concentration percentages are accurate.
**Score 0.75**: Most ratios are correct with minor errors; key outliers identified.
**Score 0.5**: Ratio concept understood but several values are wrong or key outliers missed.
**Score 0.25**: Major calculation errors or misunderstanding of the ratio concept.
**Score 0.0**: Ratios not calculated or entirely wrong.

### Criterion 2: Multi-Level Analysis (Weight: 25%)

**Score 1.0**: Analysis operates at three levels — state ratios, concentration risk across the portfolio, and district-level granularity. Each level provides distinct insight. District hotspots correctly identified.
**Score 0.75**: Three levels present but one is shallow or incomplete.
**Score 0.5**: Only two of three analytical levels provided.
**Score 0.25**: Only one level of analysis.
**Score 0.0**: No structured analysis.

### Criterion 3: Risk Framework Quality (Weight: 25%)

**Score 1.0**: Clear tier classification with defined thresholds, states properly categorized, and the framework produces actionable groupings. Notes that DC is a special case. Acknowledges limitations of the ratio as a sole risk indicator.
**Score 0.75**: Good tier system with most states correctly categorized.
**Score 0.5**: Tier concept present but thresholds unclear or categorization has errors.
**Score 0.25**: Vague risk categorization without clear criteria.
**Score 0.0**: No risk classification attempted.

### Criterion 4: Recommendations and Insight (Weight: 20%)

**Score 1.0**: Actionable recommendations tied to specific findings. Notes that high ratio alone doesn't mean high dollar risk (ND has high ratio but tiny amount). Distinguishes between ratio risk and absolute dollar risk. Mentions monitoring strategies.
**Score 0.75**: Good recommendations with some nuance.
**Score 0.5**: Generic recommendations not tied to specific data findings.
**Score 0.25**: Minimal or superficial recommendations.
**Score 0.0**: No recommendations.

---
