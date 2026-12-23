# ADR 0007: Delivery through a recette stage

Status: accepted (2026-12-23)

## Context
Placard runs on a home k3s cluster, managed in GitOps (Flux and Argo CD, repository
flux-system on GitLab). The code is on GitHub, public: Actions minutes, GHCR for public images
and environments with required reviewers cost nothing. Each change must be tried on a recette
instance before it reaches the household.

## Decision
- Two long-lived branches: `develop` feeds recette, `main` feeds prod. Changes reach `main`
  by merging `develop`.
- GitHub Actions checks every pull request and push (`make check-go`, `make check-web`,
  gitleaks) and builds the image.
- A push to `develop` publishes `ghcr.io/yroffin/pantryradar:develop-<UTC time>-<sha>` and
  `tree-<git tree hash>`.
- A push to `main` waits for approval in the `production` environment, then gives the image
  built for the same source tree the tag `main-<UTC time>-<sha>`: prod runs the bytes recette
  ran. The image is rebuilt only when that tree never went through `develop`, with a warning.
- GitHub never reaches the cluster. In the cluster, Argo CD Image Updater watches GHCR, takes
  the latest `develop-*` or `main-*` tag (alphabetical order: the time is zero padded) and
  commits it into the kustomization of the instance; Argo CD deploys it.
- Recette and prod each have their own namespace, volume and domain; both read the same
  mailbox.

## Consequences
- To deploy, merge. To roll back, revert the code (a new image goes through the same path),
  or delete the bad tag in GHCR so Image Updater falls back to the previous one: reverting
  its commit in flux-system alone does not last, it writes the newest tag again.
- The commit that lands on `main` must carry the tree of `develop` (merge with no change of
  its own on `main`), or prod gets an image recette never ran.
- Settings stay in the cluster, encrypted with SOPS in flux-system; the workflow only uses
  `GITHUB_TOKEN`.
