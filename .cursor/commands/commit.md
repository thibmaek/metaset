# Commit git changes

First check if there are already staged files: run `git diff --cached --name-only`.

If that lists one or more files, commit only the staged changes: write an atomic commit message with an appropriate tag ("feat", "fix", "docs", etc.) and run `git commit` (do not run `git add`).

If there are no staged files, then: run `git status && git diff HEAD && git status --porcelain` to see uncommitted changes, add the untracked and changed files, then create a new commit with an atomic commit message and an appropriate tag ("feat", "fix", "docs", etc.) that reflects the work.
