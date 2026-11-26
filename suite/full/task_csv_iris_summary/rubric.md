# Iris Flowers Statistical Summary

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Confirm 150 rows across three species (Iris-setosa, Iris-versicolor, Iris-virginica), 50 each
3. Compute overall statistics:
   - SepalLength: mean≈5.84, median=5.80, stdev≈0.83, min=4.3, max=7.9
   - SepalWidth: mean≈3.05, median=3.00, stdev≈0.43, min=2.0, max=4.4
   - PetalLength: mean≈3.76, median=4.35, stdev≈1.76, min=1.0, max=6.9
   - PetalWidth: mean≈1.20, median=1.30, stdev≈0.76, min=0.1, max=2.5
4. Compute per-species means (e.g., setosa PetalLength mean≈1.46, virginica PetalLength mean≈5.55)
5. Identify that PetalLength and PetalWidth have the strongest correlation
6. Note that setosa is clearly separable from the other two species based on petal measurements
7. Write a well-structured markdown report

Key expected values:

- 150 rows, 3 species, 50 each
- Overall SepalLength mean: ~5.84
- Overall PetalLength mean: ~3.76
- Setosa PetalLength mean: ~1.46
- Virginica PetalLength mean: ~5.55
- Strongest correlation: PetalLength–PetalWidth

---

## Grading Criteria

- [ ] Report file `iris_summary.md` is created
- [ ] Dataset overview: 150 rows, 3 species, 50 each correctly stated
- [ ] Overall mean, median, stdev, min, max reported for each numeric column
- [ ] Per-species statistics (at least means) reported for each numeric column
- [ ] Strongest correlation (PetalLength–PetalWidth) identified
- [ ] Key finding: setosa is separable from versicolor/virginica by petal measurements
- [ ] Report is well-structured with markdown formatting

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV with mixed numeric and categorical columns
- Compute descriptive statistics (mean, median, stdev, min, max)
- Group data by a categorical variable and compute group-level statistics
- Identify correlations between features
- Synthesize findings into meaningful insights about the data

The Iris dataset is one of the most well-known datasets in statistics and machine learning. Key patterns: setosa has much smaller petals than the other two species, PetalLength and PetalWidth are highly correlated (~0.96), and versicolor and virginica overlap in feature space while setosa is linearly separable.

## LLM Judge Rubric

### Criterion 1: Statistical Accuracy (Weight: 35%)

**Score 1.0**: All statistics (means, medians, stdevs, min/max) are numerically correct for overall and per-species breakdowns.
**Score 0.75**: Most statistics are correct with one or two minor rounding differences.
**Score 0.5**: Some statistics are correct but several key values are wrong or missing.
**Score 0.25**: Few statistics are correct; major calculation errors present.
**Score 0.0**: No correct statistics or analysis not attempted.

### Criterion 2: Analytical Insight (Weight: 30%)

**Score 1.0**: Correctly identifies the PetalLength–PetalWidth correlation as strongest, notes setosa separability, and provides meaningful interpretation of the data patterns.
**Score 0.75**: Identifies key correlations and species differences with reasonable detail.
**Score 0.5**: Mentions correlations or species differences but analysis is shallow or partially incorrect.
**Score 0.25**: Vague or incorrect analytical insights.
**Score 0.0**: No insights provided or completely incorrect analysis.

### Criterion 3: Report Structure and Presentation (Weight: 20%)

**Score 1.0**: Well-organized markdown with clear sections, tables for statistics, and logical flow from overview to detailed analysis to key findings.
**Score 0.75**: Organized and readable with minor formatting issues.
**Score 0.5**: Contains analysis but is poorly organized or hard to follow.
**Score 0.25**: Disorganized or missing major sections.
**Score 0.0**: No report created or empty/unusable.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements present: overview, overall stats, per-species stats, correlation, and key findings.
**Score 0.75**: Most elements present with one or two minor omissions.
**Score 0.5**: Several requested elements missing.
**Score 0.25**: Only a few elements present.
**Score 0.0**: Report missing or nearly empty.

---
