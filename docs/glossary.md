# Glossary

- **Drawer:** a registered project's local `swarf/` directory. It is not the
  source repository and is not itself the central store.
- **Store:** the local Git repository containing mirrored project files and
  history. Its location can change through `store_dir`; caches do not move with it.
- **Transport:** Git push/fetch or rclone transfer of store data. Both carry Git
  history; rclone does not bypass Git's object-storage costs.
- **Peer:** another machine publishing to the configured remote under its own
  machine ID. It is not another process sharing this machine's lock.
- **Machine branch:** a git remote branch named `machines/<machine_id>`, written
  by that machine. The rclone counterpart is a machine subtree, not a branch.
- **Manifest:** local bookkeeping of files previously mirrored for a project.
  Its absence does not authorize deletion of unknown files.
- **Delete hold:** a refusal to propagate a suspiciously large deletion until
  files return or the user confirms. It is not a permanent backup policy.
- **Conflict sidecar:** a separate file retaining a peer's divergent contents,
  rather than silently choosing a winner.
- **Release target:** the full frozen commit SHA requested for publication.
  It is never replaced with the latest main tip while waiting for CI.
- **CI proof:** successful runs and required jobs for that target in the fixed
  CI workflow, verified through the Actions API. A green badge or unrelated PR
  run is not proof.
