# ADR 0024: Version by impact

Status: accepted (2026-12-25)

## Context
Nothing on screen tells which version runs, and an installed app may keep an old page for a while. Image tags
carry a time and a commit, not the weight of a change. Nearly every commit is a `feat`: deducing the version from
its type would raise the minor each time.

## Decision
- The version is MAJOR.MINOR.PATCH. It starts at 1.0.0.
- `VERSION` holds MAJOR.MINOR, edited by hand in the commit that deserves it. PATCH is the number of commits since
  `VERSION` last changed: every commit raises it, and a new MAJOR.MINOR starts at 0. `scripts/version.sh` computes it.
- The impact decides, for the household and for whoever deploys:
  - major: deploying needs an action, the previous image can no longer run on the data, or a feature is removed;
  - minor: something new can be done, or the schema grows and the previous image still runs;
  - patch: everything else.
- The version is set in the web app at its build. The bar shows what the browser runs, not what the server is.
- The image gets it as a build argument, since `.git` is not sent to the build, and as a label. Its tags do not
  change: Image Updater relies on them (ADR 0007).

## Consequences
- Prod shows the number tested in recette: it is the same image.
- An image built on `main` (hotfix) counts the commits of `main`. After a squash there are fewer of them, and
  the number may go down: merge `develop` with a merge commit.
- The jobs that publish need the whole history. The script fails on a shallow clone rather than count wrong.
- Rejected: the whole version in the file (edited at each commit, conflicts), git tags (one more thing to push,
  and nothing in the diff to review).
