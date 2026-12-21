# Windows file transaction verification

**HipponySync 1.0 for Windows.** Use disposable data on an isolated test machine. The model found data loss and false-success traces under the original ordering. No invariant failure remained under the revised ordering and stated assumptions. There is no certification of physical power-loss behavior.

## Reproductions

- Legacy ordering, exFAT profile, overwrite. After moving the destination at step 5, its old name can be lost while none of the new directory entries survive. No recoverable B copy remains in this image.
- Legacy ordering, NTFS profile, add. A crash after reported success at step 12 can leave the initial empty image.
- Missing commit flush with a prepare flush. The exFAT profile can retain just the plan after cleanup starts, losing all complete payloads.
- Implementation defect. Preview a replacement, create a pending journal, then apply. The old code completed one overwrite. TestPendingRecoveryAfterPreview now observes refusal with the original untouched.

Baseline SHA-256 for sync.go was aa2c918f23ad74d831d0f29e9952837e31eb9df3bb3f6d35b49a70f28a73563e and for platform_windows.go was 80cb39b517e14aba33e915955a510fe0ed422815a59b8199a4bc6707d301cc98.

## Model contract

Crash.tla is a hand-maintained finite abstraction of Plan.install. Six initial states cover one add, overwrite or keep-both transaction under each of two storage profiles. Steps 1–3 create the journal, staged file and optional backup. Step 4 flushes the volume. Steps 5–7 move the original, optionally archive it, then publish the new name. Step 8 flushes the volume before any cleanup. Steps 9–11 remove obsolete recovery data and the plan. Step 12 flushes before returning success. A failure stops at a boundary. A crash can occur before any step or after completion. Stopped states stutter. No fairness or progress claim is needed.

The NTFS profile admits any ordered prefix since the last successful flush. The exFAT profile admits independent persistence of each changed entry since that flush, including a torn rename. Both are assumptions about possible directory images. They are not implementations of Windows drivers. Microsoft documents the difference in [metadata journaling](https://learn.microsoft.com/en-us/windows/win32/fileio/filesystem-functionality-comparison) and the privilege requirement for [volume flushing](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-flushfilebuffers).

Safe requires at least one complete recoverable version on B for an update, preservation of the previous content for keep-both, and both requested names after a successful keep-both operation. Success always requires the new destination. An interrupted add can leave no B copy. The original source remains available by assumption. Recovery can require manual use of the journal. The witness control reaches a completed keep-both operation. Three intentionally unsafe configurations violate Safe.

Assumptions include a single writer, initially stable files, unchanged source and volume identity, correct hashes, stable unaffected entries, and a device that actually persists file contents and namespace changes on successful flush. Unmodeled failures include damage to already flushed data or shared directory sectors, unrelated corruption of allocation tables, device cache dishonesty, hostile path swaps, multi-file atomicity and mistakes during manual recovery. An independent backup is essential, especially on exFAT.

## Evidence and reproduction

TLC explored 530 generated states, 304 distinct states, depth 14, empty queue. Go 1.27.5 on macOS ARM64 passed 12 top-level tests with 24 subtests and the race detector. These include 12 simulated volume-flush failures, 5 forced child exits after actual moves on the host test filesystem, 3 corrupt preparation files, and stale-journal refusal. The host harness uses a link/unlink move and simulated volume flushes. Both Windows targets passed vet and cross-compilation of the app and test binaries. No Windows execution or hardware power cuts were performed.

Run from the Windows source directory with Java 17, the TLC jar, Go and the local Codex verification skill installed.

    sh verification/check.sh

Alternatively run the positive model and Go checks with standard tools.

    cd verification
    java -cp /path/to/tla2tools.jar tlc2.TLC -config Crash.cfg Crash
    cd ..
    go test -count=1 -race ./...
    go vet ./...

Before relying on this build, use an isolated Windows test machine. Run the test suite with TEMP and TMP on a disposable NTFS volume and again on a disposable exFAT volume with permission for volume flushing. Check refusal without privileges. Test abrupt power cuts on disposable storage around every move and flush, then remount and compare names, journal and hashes against an independent copy. Keep production drives disconnected.
