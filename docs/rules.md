# Rules

## GV001

**Large tracked files** · default severity `medium` · option `max_file_size_mb` (default 10)

Large files bloat every clone. GitVitals checks file size only and never reads contents. **Fix:** move the file to Git
LFS or external storage, or run `git rm --cached` and ignore it.

## GV002

**Committed environment files** · default severity `high`

Matches `.env` and `.env.*` in any directory, case-insensitively, except
`.env.example`, `.env.sample` and `.env.template`. Contents are never read or printed. **Fix:** `git rm --cached`, add
the file to `.gitignore`, rotate any secrets, and commit a `.env.example`. Removing a file doesn't remove it from
history.

## GV003

**Missing README** · default severity `low`

No tracked `README*` file (any case) at the repository root. **Fix:** add a `README.md`.

## GV004

**Missing LICENSE** · default severity `low`

No tracked `LICENSE*`, `LICENCE*` or `COPYING*` file at the repository root. **Fix:** add a licence;
see <https://choosealicense.com>.

## GV005

**Missing .gitignore** · default severity `medium`

No tracked `.gitignore` at the repository root. **Fix:** add one; see <https://github.com/github/gitignore>.