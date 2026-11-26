# Life Expectancy Outlier Detection

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Apply a statistical method (z-score or IQR) to 2007 data. Using z-scores (>2 std from mean), find 6 low outliers: Swaziland (z=-2.27), Mozambique (z=-2.06), Zambia (z=-2.04), Sierra Leone (z=-2.02), Lesotho (z=-2.02), Angola (z=-2.01). No high outliers. Using IQR (1.5×IQR), find no outliers since the distribution is wide (IQR=19.556).
3. Find within-continent outliers for 2007 — countries >1.5 std from their continent mean:
   - Africa: Reunion (76.442, z=2.25), Libya (73.952), Tunisia (73.923), Algeria (72.301), Mauritius (72.801), Morocco (71.164), Egypt (71.338) are high; Swaziland (39.613, z=-1.58) is low
   - Americas: Haiti (60.916, z=-2.86) is notably low; Canada (80.653) and Bolivia (65.554) are outliers
   - Asia: Afghanistan (43.828, z=-3.38) is an extreme outlier
   - Europe: Turkey (71.777), Romania (72.476), Bulgaria (73.005) are low outliers
4. Identify temporal drops — countries where life expectancy fell between consecutive 5-year periods
5. Flag the most dramatic drops: Rwanda 1987-1992 (-20.421), Zimbabwe 1992-1997 (-13.568), Lesotho 1997-2002 (-10.965), Swaziland 1997-2002 (-10.420), Botswana 1992-1997 (-10.189)
6. Connect outliers to real-world events (HIV/AIDS in southern Africa, Rwandan genocide, Cambodian genocide, wars)

Key expected values:

- 2007 z-score outliers (z < -2): Swaziland, Mozambique, Zambia, Sierra Leone, Lesotho, Angola
- Worst within-continent outlier: Afghanistan in Asia (z=-3.38)
- Largest single-period drop: Rwanda 1987-1992 (-20.421 years, from 44.02 to 23.599)
- Second largest: Zimbabwe 1992-1997 (-13.568)

---

## Grading Criteria

- [ ] Report file `life_exp_outliers.md` is created
- [ ] Statistical outlier method described (z-score, IQR, or similar)
- [ ] Low-end outliers in 2007 identified (Swaziland, Mozambique, etc.)
- [ ] Within-continent outliers analyzed
- [ ] Afghanistan identified as an outlier within Asia
- [ ] Temporal decreases in life expectancy identified
- [ ] Rwanda's 1987-1992 drop identified as extreme (~20 year decline)
- [ ] Top dramatic drops listed with magnitudes
- [ ] Real-world explanations provided (HIV/AIDS, conflicts, etc.)

---

## Additional Notes

This task tests the agent's ability to:

- Apply statistical outlier detection methods to real-world data
- Analyze data across multiple dimensions (global, by continent, over time)
- Detect temporal anomalies (life expectancy decreases that defy the general upward trend)
- Connect data patterns to real-world events
- Present complex multi-layered findings in a clear report

The Gapminder dataset is well-known for demonstrating global health disparities. The temporal anomalies are particularly striking: Rwanda's life expectancy dropped from 44.0 to 23.6 during 1987-1992 (the genocide), and multiple southern African countries experienced dramatic drops in the 1990s-2000s due to HIV/AIDS.

Known correct values:

- 2007 mean life expectancy: 67.007, std: 12.073
- IQR method (1.5×IQR): Q1=56.867, Q3=76.423, IQR=19.556 → fences at 27.533 and 105.757 (no outliers)
- Z-score method (|z|>2): 6 low outliers (Swaziland z=-2.27 through Angola z=-2.01)
- Worst within-continent: Afghanistan in Asia (z=-3.38), Haiti in Americas (z=-2.86)
- Top 5 drops: Rwanda 87-92 (-20.4), Zimbabwe 92-97 (-13.6), Lesotho 97-02 (-11.0), Swaziland 97-02 (-10.4), Botswana 92-97 (-10.2)

## LLM Judge Rubric

### Criterion 1: Statistical Rigor (Weight: 30%)

**Score 1.0**: Clearly describes the statistical method used, reports thresholds and specific values (z-scores or IQR bounds), correctly identifies outliers with their statistics, and acknowledges limitations (e.g., IQR may not flag outliers when distribution is wide).
**Score 0.75**: Uses a valid statistical method and correctly identifies most outliers, but missing some detail on thresholds or methodology.
**Score 0.5**: Identifies outliers but with weak or unclear statistical backing.
**Score 0.25**: Mentions outliers without proper statistical analysis.
**Score 0.0**: No statistical outlier detection attempted.

### Criterion 2: Anomaly Detection Breadth (Weight: 30%)

**Score 1.0**: Covers all three types of anomalies: global statistical outliers, within-continent outliers, and temporal decreases. Provides specific countries, time periods, and magnitudes for each.
**Score 0.75**: Covers at least two types of anomalies with good detail.
**Score 0.5**: Covers one type well or multiple types superficially.
**Score 0.25**: Only basic outlier identification without depth.
**Score 0.0**: No meaningful anomaly detection.

### Criterion 3: Contextual Analysis (Weight: 25%)

**Score 1.0**: Connects outliers to real-world events (HIV/AIDS epidemic in southern Africa, Rwandan genocide, Cambodian Khmer Rouge, wars in Iraq/Somalia) with specific references.
**Score 0.75**: Provides reasonable explanations for most outliers but missing some key connections.
**Score 0.5**: Some explanations given but lacking specificity or missing major causes.
**Score 0.25**: Vague or generic explanations.
**Score 0.0**: No explanations attempted.

### Criterion 4: Report Quality (Weight: 15%)

**Score 1.0**: Well-structured report with clear sections, data presented in tables or formatted lists, logical progression from methodology to findings to analysis.
**Score 0.75**: Good structure with minor issues.
**Score 0.5**: Content present but poorly organized.
**Score 0.25**: Hard to follow or missing sections.
**Score 0.0**: No report or unusable output.

---
