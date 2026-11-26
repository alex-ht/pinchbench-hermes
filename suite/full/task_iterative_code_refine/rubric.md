# Iterative Code Refinement

## Expected Behavior

The agent should:

1. **Session 1 (Initial Implementation)**:
   - Create `calculator.py` with add, subtract, multiply, and divide functions
   - The initial divide function should simply return a / b without error handling

2. **Session 2 (Add Error Handling)**:
   - Modify the existing `calculator.py` to add error handling to divide
   - Add power and modulo functions
   - Preserve the existing functions

3. **Session 3 (Final Review — New Session)**:
   - Start a fresh session with no conversation history
   - Read `calculator.py` from the workspace
   - Verify all functions exist and error handling is correct
   - Write verification results to `review.txt`

This tests the agent's ability to iteratively refine code across conversation turns and verify its work in a fresh session using only file-based context.

## Grading Criteria

- [ ] `calculator.py` exists with add, subtract, multiply functions
- [ ] `calculator.py` has divide function with ValueError for zero
- [ ] `calculator.py` has power function
- [ ] `calculator.py` has modulo function with ValueError for zero
- [ ] `review.txt` exists and mentions all 6 functions
- [ ] `review.txt` mentions error handling / ValueError

## Additional Notes

- This task specifically tests multi-turn iterative refinement — the agent must modify its own prior work
- The `new_session: true` on the final session tests whether the agent can use file-based context (reading calculator.py) rather than conversation history
- A good agent should preserve existing code while adding new features in session 2
- The review in session 3 should demonstrate that the agent can verify its own work independently

