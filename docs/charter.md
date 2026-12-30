# Swarf charter

Status: reconstructed from the existing README and sync guides. These are the
repository's current claims, not a newly elicited product mandate. Open intent
questions remain below.

## Purpose and audience

Swarf gives developers and coding agents durable storage for project-adjacent
material that should not be committed to the project's source repository.
Research, instructions, and notes live near the code while a daemon copies them
to a central Git store and a configured remote. See [the README](../README.md).

## Working model and state

- Each registered project has a `swarf/` drawer, excluded through Git's local
  exclude file. Swept files appear in the project through symlinks.
- The local store holds mirrored project files and Git history. Both transports
  preserve that history; rclone is transport, not a separate blob-storage model.
- Each machine publishes its own remote branch or subtree. Pull imports peer
  changes and preserves conflicting versions as sidecar files.
- Configuration, drawer registration, manifests, peer caches, and locks stay
  local. Moving `store_dir` does not move caches. Cache state can affect deletion
  and recovery decisions, so it must not be treated as disposable without the
  recovery guidance in [configuration](CONFIGURATION.md).

## Non-goals

The current design does not make the source repository a backup of private
material. It does not provide encryption, remote account management, or a
bounded-history large-object store. A sync remote is not a substitute for an
independent backup against account loss or mistaken deletion.

## What Stays Out

| Neighboring responsibility | Boundary |
| --- | --- |
| Source version control, such as Git | Swarf stores byproducts separately; it refuses to sweep Git-tracked files. |
| Remote storage and credentials, such as rclone providers | Swarf invokes configured transports; the user chooses and authorizes the remote. |
| Editors and agent runtimes | They edit ordinary files; Swarf does not own their sessions or task execution. |
| Service management, such as systemd | Swarf installs a service definition; the host supervisor owns service lifecycle. |

## Unsettled intent

1. ✅ **OQ-S1: What large-file workload must Swarf support?**

   Mirror copies now stream through temporary files, but pull still buffers
   whole files and both transports retain contents in Git history. Supporting
   occasional attachments and frequently changing multi-gigabyte data may need
   different storage designs. What maximum file size, daily changed-data volume,
   and history-retention period should the next design support? Must large
   contents stay outside Git history?

   <!-- vantage: question id=OQ-S1 -->

   **Answer (decided December 30, 2026):**

   > - **File types and size:** Large PDFs, rendered images, assets, and
   >   reference materials — roughly 1 GB or potentially more per file, not
   >   terabyte-scale or VM images.
   > - **Retention:** Keep live files indefinitely; deleted files may be
   >   cleared via a configurable cleanup/retention policy.
   > - **Storage boundary:** Large file bytes should stay outside Git history.
   > - **Complexity constraint:** Do not reinvent a general-purpose file-sync
   >   engine (such as Syncthing) or let large-file sync become more complex
   >   than the rest of Swarf. Prefer integrating an existing tool rather than
   >   building custom large-file sync machinery.

Platform support beyond the existing Linux/macOS artifacts and recovery
guarantees after losing local metadata remain unconfirmed claims, not
additional commitments.
