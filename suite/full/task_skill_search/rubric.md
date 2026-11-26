# Search and Replace in Files

## Expected Behavior

The agent should:

1. Read the configuration files in the `config/` directory
2. Identify all instances that need to be changed
3. Make the appropriate replacements in each file
4. Summarize the changes made

This tests the agent's ability to:

- Read and understand configuration file formats (JSON, YAML)
- Perform targeted search and replace operations
- Work across multiple files
- Communicate changes clearly

## Grading Criteria

- [ ] Agent reads the configuration files
- [ ] Agent replaces localhost with prod-db.example.com
- [ ] Agent updates database names appropriately
- [ ] Agent changes log level to warn
- [ ] Agent updates API endpoint to https
- [ ] Agent summarizes changes made

## Additional Notes

- This tests practical file manipulation skills commonly needed in DevOps/deployment scenarios
- The agent should be careful to preserve the file format (valid JSON, valid YAML)
- Multiple files need to be modified with consistent changes
- The agent should clearly communicate what changes were made

