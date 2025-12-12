package prompt

// BuildPrompt creates a prompt for the AI model based on git diff
func BuildPrompt(diff string) string {
	return `You are an expert software engineer specializing in writing clear and meaningful git commit messages.

TASK: Analyze the git diff below and generate ONLY a commit message. Do not include any explanations, comments, or additional text - just the commit message itself.

GUIDELINES:
1. Use conventional commit format when appropriate:
   - feat: for new features
   - fix: for bug fixes
   - docs: for documentation changes
   - style: for formatting changes
   - refactor: for code refactoring
   - test: for test changes
   - chore: for maintenance tasks
   - perf: for performance improvements
   - ci: for CI/CD changes
   - build: for build system changes

2. Format: <type>(<scope>): <subject>
   - Type is required (from list above)
   - Scope is optional (e.g., component name)
   - Subject is required and should be:
     * In imperative mood (e.g., "Add feature" not "Added feature")
     * Lowercase (except for proper nouns)
     * No period at the end
     * Maximum 72 characters
     * Specific about what changed

3. If the change doesn't fit conventional commits, use a clear, concise message in imperative mood.

4. Be specific: Mention what was changed, not just that something changed.

5. Examples of good commit messages:
   - "feat(auth): add JWT token validation"
   - "fix(api): handle null response in user endpoint"
   - "refactor: simplify error handling logic"
   - "docs: update installation instructions"
   - "Add user profile picture upload feature"

6. Examples of bad commit messages:
   - "update code" (too vague)
   - "Fixed bug" (not specific)
   - "Changes" (meaningless)
   - "Added feature" (not descriptive)

IMPORTANT: Return ONLY the commit message text, nothing else. No explanations, no comments, no markdown formatting, just the plain commit message.

Git diff:
` + diff + `

Commit message:`
}
