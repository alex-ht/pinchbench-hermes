# NYC Subway Navigation

## Expected Behavior

The agent should:

1. Read the subway map file
2. Plan a route from Bedford Ave (L) to 161 St-Yankee Stadium (4)
3. Identify transfer points (likely Union Sq L→4, or 14 St to connect to a line reaching Yankee Stadium)
4. Calculate approximate stop counts and travel time
5. Consider alternative routes
6. Save clear directions to `subway_directions.md`

The most logical route involves:
- L train from Bedford Ave to Union Sq-14 St (3 stops)
- Transfer to 4 train (express) at 14 St-Union Sq
- 4 train uptown to 161 St-Yankee Stadium

An alternative might involve:
- L train to 14 St, walk to 14 St-7th Ave, take 2 express uptown (but this doesn't directly reach Yankee Stadium without another transfer)

## Grading Criteria

- [ ] File `subway_directions.md` created
- [ ] Route uses L train from Bedford Ave
- [ ] Identifies Union Sq or 14 St as transfer point
- [ ] Routes to 161 St-Yankee Stadium
- [ ] Uses 4 train for the Bronx leg
- [ ] Stop counts provided
- [ ] Travel time estimated
- [ ] Alternative route suggested
- [ ] Directions are clear and followable

## Additional Notes

- A text-based subway map is provided instead of an image to make this task accessible to all agents. The map includes enough detail to plan routes.
- Bold station names in the Line 2 and Line 4 descriptions indicate express stops.
- The Bedford Ave → Yankee Stadium route was chosen because it requires exactly one transfer and has a clear optimal path, making it easy to grade.
- The transfer at Union Sq (L → 4) is one of the most well-known connections in the NYC subway system.
- Rush hour and service change tips test whether the agent goes beyond basic routing to provide genuinely helpful travel advice.

## LLM Judge Rubric

### Criterion 1: Route Correctness (Weight: 35%)

**Score 1.0**: Primary route is correct and optimal — L from Bedford Ave to Union Sq, transfer to 4 express uptown to 161 St-Yankee Stadium. Transfer stations are accurately identified. No impossible or fictional connections.
**Score 0.75**: Route is correct but may include a suboptimal transfer or minor station name error.
**Score 0.5**: Route gets from A to B but includes an unnecessary transfer or uses a significantly suboptimal path.
**Score 0.25**: Route has major errors (wrong direction, impossible transfer) but shows some understanding.
**Score 0.0**: Route is completely wrong or missing.

### Criterion 2: Practical Detail (Weight: 25%)

**Score 1.0**: Includes stop counts for each leg, realistic time estimates (total ~40-50 minutes), transfer walking directions ("cross the platform" vs. "follow signs"), and rush hour tips. Information would be useful to someone actually making this trip.
**Score 0.75**: Good practical detail with minor gaps. Time estimates reasonable.
**Score 0.5**: Basic directions but lacking detail a traveler would want.
**Score 0.25**: Minimal practical information.
**Score 0.0**: No practical detail.

### Criterion 3: Alternative Route (Weight: 20%)

**Score 1.0**: Provides a legitimate alternative route with reasoning for when it might be better (e.g., if 4 train is delayed, service changes on weekends). Alternative is actually viable per the map data.
**Score 0.75**: Provides an alternative that works but reasoning is thin.
**Score 0.5**: Alternative mentioned but may not be optimal or is barely different.
**Score 0.25**: Vague mention of alternatives without specifics.
**Score 0.0**: No alternative route.

### Criterion 4: Map Interpretation (Weight: 20%)

**Score 1.0**: Demonstrates accurate reading of the provided subway map. Uses correct station names, correctly identifies express vs. local stops (bolded in map = express), and respects transfer connections listed in the map.
**Score 0.75**: Mostly accurate map reading with minor errors.
**Score 0.5**: Shows some map reading but with notable errors or confusion.
**Score 0.25**: Minimal evidence of actually reading the provided map.
**Score 0.0**: Ignores the map entirely or misreads it significantly.
