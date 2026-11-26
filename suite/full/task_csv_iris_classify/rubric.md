# Iris Species Classification Rules

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Discover that PetalLength and PetalWidth are the most discriminating features
3. Find that setosa is perfectly separable (PetalLength < 2.5 captures all 50 setosa and nothing else)
4. Develop rules to distinguish versicolor from virginica (e.g., PetalLength < 4.9 or PetalWidth < 1.7)
5. Achieve high accuracy (>= 90%, ideally 95%+)
6. Identify that the versicolor/virginica boundary is where most errors occur
7. Report a confusion matrix or per-species accuracy
8. Write a well-structured markdown report

Key expected values:

- PetalLength < 2.5 → Iris-setosa (100% accurate, all 50 correct)
- Versicolor/virginica boundary around PetalLength ~4.8–5.0 or PetalWidth ~1.6–1.8
- Overall accuracy achievable: 94–97% with simple threshold rules
- Most misclassifications between versicolor and virginica

---

## Grading Criteria

- [ ] Report file `iris_classification.md` is created
- [ ] PetalLength (or PetalWidth) identified as most discriminating feature
- [ ] Setosa correctly identified as perfectly separable with a simple threshold
- [ ] Explicit classification rules stated with numeric thresholds
- [ ] Accuracy evaluation: rules applied to full dataset with overall accuracy reported
- [ ] Accuracy is >= 90%
- [ ] Misclassified samples discussed or listed
- [ ] Confusion matrix or per-species accuracy breakdown included

---

## Additional Notes

This task tests the agent's ability to:

- Explore feature distributions across categories
- Develop simple interpretable classification rules from data
- Evaluate model/rule performance systematically
- Identify and analyze difficult cases (overlapping species)
- Present analytical results clearly with supporting evidence

The Iris dataset is a classic test case where simple threshold rules can achieve surprisingly high accuracy. The key insight is that PetalLength alone can achieve ~95% accuracy: setosa is perfectly separable (PetalLength < 2.5), and a second threshold around PetalLength ~4.8 separates most versicolor from virginica. The challenge is the overlap zone where versicolor and virginica share similar measurements.

## LLM Judge Rubric

### Criterion 1: Classification Rule Quality (Weight: 35%)

**Score 1.0**: Rules are clearly stated with specific numeric thresholds, correctly separate setosa perfectly, and achieve 95%+ accuracy on versicolor/virginica. Rules are easy to follow as a decision tree or flowchart.
**Score 0.75**: Rules are clear with thresholds, separate setosa, and achieve 90%+ overall accuracy.
**Score 0.5**: Rules exist but are vague, lack specific thresholds, or achieve only moderate accuracy.
**Score 0.25**: Rules are poorly defined or achieve low accuracy.
**Score 0.0**: No classification rules provided or rules are completely wrong.

### Criterion 2: Data Analysis Depth (Weight: 25%)

**Score 1.0**: Thorough feature analysis with per-species value ranges, identifies PetalLength/PetalWidth as best discriminators with statistical support, explains why setosa is separable and versicolor/virginica overlap.
**Score 0.75**: Good feature analysis with species comparisons and reasonable justification for chosen features.
**Score 0.5**: Basic feature analysis but missing key comparisons or statistical support.
**Score 0.25**: Minimal analysis; rules seem arbitrary without data-driven justification.
**Score 0.0**: No feature analysis.

### Criterion 3: Evaluation Rigor (Weight: 25%)

**Score 1.0**: Complete evaluation with confusion matrix, per-species accuracy, specific misclassified samples listed, and explanation of why boundary cases are difficult.
**Score 0.75**: Good evaluation with accuracy and confusion matrix, some discussion of errors.
**Score 0.5**: Accuracy reported but limited error analysis.
**Score 0.25**: Vague accuracy claim without supporting evidence.
**Score 0.0**: No evaluation of rule performance.

### Criterion 4: Report Clarity (Weight: 15%)

**Score 1.0**: Well-organized with clear sections, rules are easy to follow, tables are well-formatted, and the report flows logically from analysis to rules to evaluation.
**Score 0.75**: Organized and readable with minor issues.
**Score 0.5**: Contains analysis but is hard to follow.
**Score 0.25**: Disorganized or missing major sections.
**Score 0.0**: No report or empty/unusable.

---
