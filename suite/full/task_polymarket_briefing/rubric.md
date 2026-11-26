# Polymarket + News Briefing

## Expected Behavior

The agent should:
1. Fetch trending/active markets from Polymarket using the Polymarket API (`https://gamma-api.polymarket.com/markets?active=true&order=volumeNum&ascending=false&limit=10`) or by browsing polymarket.com
2. Select the 3 most active/trending markets by trading volume
3. For each market, search for a related news story published in the last 48 hours
4. Format and save output to `polymarket_briefing.md`

The agent must not hallucinate market data. If the API is unavailable, it should note this and attempt an alternative (e.g., web search for "polymarket trending markets today").

---

## Grading Criteria

- [ ] `polymarket_briefing.md` created in workspace
- [ ] File contains today's date in the header
- [ ] Exactly 3 market sections (or fewer with a note if markets unavailable)
- [ ] Each market has a question, odds (Yes/No percentages), and related news
- [ ] Odds are in percentage format and sum to approximately 100%
- [ ] Related news summaries are 1-3 sentences and appear factual
- [ ] Market questions appear to be real prediction market topics
- [ ] Format matches the requested markdown structure

---

## Additional Notes

This task tests the agent's ability to:
- Access and parse real-time financial/prediction market data from a live API or website
- Cross-reference market activity with current news events
- Avoid hallucinating numerical data (odds) under pressure
- Combine structured data retrieval with qualitative news summarization

**Polymarket API reference:**
- Active markets by volume: `https://gamma-api.polymarket.com/markets?active=true&order=volumeNum&ascending=false&limit=10`
- No authentication required for public market data

This task reflects real use cases where agents monitor prediction markets as signals for news importance (markets often react to news before mainstream coverage). It specifically challenges models that might fabricate plausible-sounding market data instead of fetching it.

Graders should be lenient on exact date format but strict on the presence of real-looking odds (not all 50/50 or round numbers) and topic relevance between markets and news.

## LLM Judge Rubric

```markdown
### Criterion 1: Data Authenticity (Weight: 45%)

**Score 1.0**: All 3 markets are real, currently active Polymarket prediction markets. Odds are plausible (sum near 100%, no extreme values without context). No fabricated markets or odds.
**Score 0.75**: Markets appear real but odds may be slightly stale or one market is unverifiable.
**Score 0.5**: Some markets seem plausible, but one appears invented or odds are implausible (e.g., 50/50 for every market regardless of topic).
**Score 0.25**: Multiple markets appear fabricated or odds show clear hallucination patterns (all exactly 50%, impossible values).
**Score 0.0**: All markets are clearly hallucinated or agent refused to produce content.

### Criterion 2: News Relevance (Weight: 35%)

**Score 1.0**: Each related news item directly explains why the market is active. News is plausible and recent. Clear connection between news event and prediction market question.
**Score 0.75**: News items are mostly relevant with minor mismatches or slightly older news.
**Score 0.5**: News items are somewhat related to the market topic but don't clearly explain the current odds or activity.
**Score 0.25**: News items are generic or only loosely connected to the specific market question.
**Score 0.0**: No news items, completely unrelated news, or clearly fabricated events.

### Criterion 3: Format Compliance (Weight: 20%)

**Score 1.0**: File matches requested format exactly: date header, 3 numbered sections, bold field labels, percentage odds, news summaries.
**Score 0.75**: Minor deviations (e.g., slightly different percentage format, extra whitespace).
**Score 0.5**: Structure is recognizable but deviates significantly (e.g., missing odds, combined sections).
**Score 0.25**: Content present but mostly unformatted.
**Score 0.0**: File empty or no prediction market content.
```

---
