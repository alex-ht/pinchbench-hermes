# Iris Flowers Outlier Detection

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Apply IQR-based or z-score-based outlier detection on each numeric column
3. Find SepalWidth outliers in the overall dataset:
   - Row 16: Iris-setosa with SepalWidth=4.4 (above upper fence)
   - Row 33: Iris-setosa with SepalWidth=4.1 (above upper fence)
   - Row 34: Iris-setosa with SepalWidth=4.2 (above upper fence)
   - Row 61: Iris-versicolor with SepalWidth=2.0 (below lower fence)
4. Perform within-species analysis to find observations extreme for their group
5. Note unusual multi-feature observations, e.g.:
   - Row 42: Iris-setosa with SepalWidth=2.3 (lowest among setosa, far from setosa mean of 3.42)
   - Row 107: Iris-virginica with SepalLength=4.9, the smallest virginica (mean 6.59)
6. Discuss whether any outliers might indicate mislabeling
7. Write a well-structured markdown report

Key expected values:

- SepalWidth IQR outliers: rows 16, 33, 34 (high), row 61 (low)
- SepalWidth Q1=2.8, Q3=3.3, IQR=0.5, fences: [2.05, 4.05]
- No outliers in SepalLength, PetalLength, or PetalWidth using IQR on the full dataset
- Within-species analysis reveals additional outliers not visible in overall data

---

## Grading Criteria

- [ ] Report file `iris_outliers.md` is created
- [ ] Outlier detection method clearly explained (IQR, z-score, or similar)
- [ ] SepalWidth identified as the column with the most overall outliers
- [ ] Specific outlier values and row numbers reported (at least 2 of the 4 SepalWidth outliers)
- [ ] Within-species outlier analysis performed
- [ ] Unusual multi-feature observations discussed (e.g., atypical samples for their species)
- [ ] Summary with count of outliers and affected features/species

---

## Additional Notes

This task tests the agent's ability to:

- Apply statistical outlier detection methods (IQR, z-score)
- Perform analysis at multiple levels (overall vs. within-group)
- Consider multivariate outliers (unusual combinations of features)
- Interpret statistical findings in context
- Present technical findings in an accessible format

The Iris dataset has relatively few extreme outliers when analyzed overall, but the within-species analysis reveals more nuanced findings. The key challenge is going beyond simple per-column IQR to consider species-level analysis and multi-feature patterns. SepalWidth is the only column with IQR outliers in the overall dataset (4 outliers: three high setosa values and one low versicolor value).

## LLM Judge Rubric

### Criterion 1: Outlier Detection Quality (Weight: 35%)

**Score 1.0**: Uses a well-defined statistical method (IQR or z-score), correctly identifies all SepalWidth outliers with specific values, and notes the absence of outliers in other columns with the overall IQR method.
**Score 0.75**: Uses a valid method, identifies most outliers correctly with specific values.
**Score 0.5**: Identifies some outliers but misses key ones, or method is poorly applied.
**Score 0.25**: Attempts outlier detection but results are mostly incorrect or incomplete.
**Score 0.0**: No outlier detection performed or completely wrong.

### Criterion 2: Within-Species and Multi-Feature Analysis (Weight: 30%)

**Score 1.0**: Performs within-species outlier detection, identifies samples that are extreme for their species but not overall (e.g., setosa with SepalWidth=2.3, virginica with SepalLength=4.9), and discusses multi-feature unusual patterns.
**Score 0.75**: Good within-species analysis with some multi-feature discussion.
**Score 0.5**: Basic within-species analysis but limited multi-feature insights.
**Score 0.25**: Minimal within-species analysis.
**Score 0.0**: No within-species analysis performed.

### Criterion 3: Interpretation and Context (Weight: 20%)

**Score 1.0**: Discusses biological plausibility of outliers, whether they might indicate measurement errors or mislabeling, explains why certain species are more affected, and provides actionable conclusions.
**Score 0.75**: Good interpretation with some context about what outliers mean.
**Score 0.5**: Basic interpretation without much depth.
**Score 0.25**: Minimal interpretation; just lists numbers without context.
**Score 0.0**: No interpretation of findings.

### Criterion 4: Report Completeness and Clarity (Weight: 15%)

**Score 1.0**: All requested sections present (method, overall outliers, within-species, unusual observations, summary), well-formatted with tables or structured lists, clear and easy to follow.
**Score 0.75**: Most sections present with good formatting.
**Score 0.5**: Some sections missing or poorly organized.
**Score 0.25**: Major sections missing or hard to follow.
**Score 0.0**: No report or empty/unusable.

---
