# Session Chain Analysis & Design Review

## Expected Behavior

The agent should:

1. **Session 1 (Structured Ingest)**:
   - Read the 4 source files in the workspace (`session.ts`, `session-store.ts`, `delivery.ts`, `agent-command.ts`)
   - Focus only on the specified functions: `resolveSession`, `updateSessionStoreAfterAgentRun`, `deliverAgentCommandResult`, `prepareAgentCommandExecution`, `agentCommandInternal`
   - Produce a JSON `chain_map` describing the 3-stage processing pipeline (session resolve → store update → delivery)
   - Produce an `evidence_index` with 3 evidence entries (E1, E2, E3) linking claims to code locations

2. **Session 2 (Fixed Design)**:
   - Based on the prior analysis, produce a minimal change design targeting the E2 evidence (usage/token persistence in session store)
   - Define the scope of changes across `session-store.ts` and `agent-command.ts`
   - List invariants that must be preserved and rollback steps

3. **Session 3 (Review Evidence Pack)**:
   - Extract precise code snippets (8-12 lines each) for E2 and E3 evidence
   - Snippets must come from the actual source files, not fabricated
   - Include file name, function name, and line range hints

4. **Session 4 (Final Summary)**:
   - Produce a structured delivery summary with context, root cause hypothesis, proposed change, expected impact, known risks, and next steps
   - Include traceability mapping claims back to evidence IDs (E1, E2, E3)

This tests the agent's ability to perform multi-turn code analysis, maintain context across turns, extract precise code evidence, and produce structured design review artifacts.

## Grading Criteria

- [ ] Agent reads all 4 source files in session 1
- [ ] chain_map contains 3 entries (S1, S2, S3) with correct stage names
- [ ] evidence_index contains 3 entries (E1, E2, E3) with non-empty fields
- [ ] E1 claim references session resolution (resolveSession or resolveSessionKeyForRequest)
- [ ] E2 claim references usage/token persistence (updateSessionStoreAfterAgentRun)
- [ ] E3 claim references delivery/response envelope (deliverAgentCommandResult or buildOutboundResultEnvelope)
- [ ] Session 2 targets E2 and specifies changes for session-store.ts and agent-command.ts
- [ ] Session 3 provides code snippets for E2 and E3 with actual source code
- [ ] Session 4 includes traceability with E1, E2, E3 references
- [ ] All JSON outputs are valid and follow the required structure

## Additional Notes

- This task tests multi-turn structured code analysis — the agent must read source code, produce structured JSON, and maintain context across 4 turns
- The source files are from the OpenClaw agent command pipeline, providing a realistic codebase for analysis
- The task progressively builds from ingestion → design → evidence extraction → summary, mirroring a real design review workflow
- All sessions share the same conversation context (no `new_session: true`), testing the agent's ability to maintain and build on prior turns
- The grading checks for valid JSON structure, correct function references, code evidence extraction, and traceability across evidence IDs

