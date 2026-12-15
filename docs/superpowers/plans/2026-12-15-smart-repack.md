# Smart Repack (unpack zip-based files, recompress strongly) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Auto mode decides per send whether zip-based files (docx, xlsx, pptx, zip) are worth unpacking, recompressing with a strong codec, and restoring on the receiver.

**Architecture:** A new pure-Go package `repack` turns a zip-based file into a `.crocpack` file (zip metadata + members stored uncompressed, then zstd) and back. The sender app stages `.crocpack` temp files in place of the originals and sends them as ordinary files. The receiver app restores them in `OnAcceptRequest`/finish. The Auto chooser (`autotech_decide.go`) estimates the gain from a sample and enables repack only when the link is slow enough for the gain to pay.

**Tech Stack:** Go (croc fork `third_party/croc`, `github.com/klauspost/compress/zstd`), Wails v3 bindings, React/TS, vitest.

**Spec:** user request 2026-12-15 ("them chuc nang giai nen ... tu dong biet file da nen nao nen giai nen de truyen di"), measurement in chat 2026-12-15 (15 office files, 58 MB: whole-file 82.9%, unzip+zlib 85.0%, unzip+xz 74.2%; gain only for text-heavy xlsx/docx, none for image-heavy docx).

## Global Constraints

- Restored file must open correctly but is NOT byte-identical (deflate output differs); say so in the UI text and the plan's final notes. Member names, order, timestamps, and content bytes are preserved.
- Default OFF. Auto may suggest/enable only when estimated wire saving >= 15% AND time saved > 0 at the measured link speed (cost model in `autotech_decide.go`).
- Both machines need the new version; a receiver without it gets a plain `.crocpack` file. The sender must show this in the Reason text when repack is chosen.
- Expansion limit: refuse to unpack when the sum of member sizes > 2 GiB or ratio > 200x (zip bomb); refuse encrypted members and zip64 > 4 GiB; fall back to sending the original.
- Never touch the user's original file; temp files live in `os.MkdirTemp` and are removed on finish/cancel/error.
- UI strings via `useT()` in `vi.json` and `en.json`; reply language Vietnamese first.
- Never hard-code relay IP/password.

## Review Focus

- Zip-slip: member name `../../x` or absolute path must be rejected on restore (test pins it).
- Corrupt/truncated/encrypted zip: sender falls back to the original file, no error shown as failure.
- Cancel or error mid-send: temp `.crocpack` and temp dir are deleted (test pins it).
- Receiver restore fails (disk full, corrupt pack): the `.crocpack` is kept and the user is told, nothing is deleted.
- Name collision on the receiver with ForceResend/Overwrite: restored file follows the same rule as a normal received file.
- Already-small files and tiny totals (< 1 MiB): never repacked.

## File Structure

- Create `croc-desktop/repack/repack.go` and `repack_test.go`: `Detect`, `Pack`, `Unpack`, limits.
- Modify `croc-desktop/autotech_sample.go`: add repack gain estimate to `dataSample`.
- Modify `croc-desktop/autotech_decide.go`: `Repack bool` and `RepackSaving float64` in `techniqueAdvice`, decision rule.
- Create `croc-desktop/repack_stage.go` + test: stage/cleanup temp packs for a send; restore on receive.
- Modify `croc-desktop/app.go` (`StartSendWith`), `transfer.go` (receive finish, cleanup).
- Modify frontend: `src/api.ts`, `components/live/TechniquePicker.tsx`, locales, regenerate bindings.
- Update `README.md` and `release/HUONG-DAN.txt`.

### Task 1: repack package

**Files:** Create `croc-desktop/repack/repack.go`, `croc-desktop/repack/repack_test.go`.

**Interfaces:**
- Produces: `func Detect(path string) (bool, error)` (zip magic + extension in docx/xlsx/pptx/zip/jar/odt, size >= 64 KiB); `func Pack(src, dst string) (inflated int64, err error)`; `func Unpack(src, dstFile string) error`; `var ErrUnsupported, ErrTooLarge`.

- [ ] Test `TestRoundTripPreservesMembers`: build a zip of 3 members (text, binary, empty dir), Pack then Unpack, open result with `archive/zip`, assert names, order, contents, modification times equal.
- [ ] Test `TestPackRejectsZipSlip`, `TestPackRejectsEncrypted`, `TestPackRejectsBomb` (ratio > 200x), `TestUnpackRejectsTraversalName` (hand-crafted pack with `../x`).
- [ ] Run `go test ./repack/ -count=1`. Expected: FAIL (undefined).
- [ ] Implement with `archive/zip` (read members raw-decompressed) and `zstd.NewWriter` at `SpeedBestCompression`; pack layout: magic `CRPK1`, JSON header (names, sizes, mtimes, flags), then zstd stream of the concatenated member bytes. Unpack re-zips with `zip.Deflate`.
- [ ] Run tests. Expected: PASS. Commit.

### Task 2: gain estimate and decision rule

**Files:** Modify `autotech_sample.go`, `autotech_decide.go`, `autotech_decide_test.go`.

**Interfaces:**
- Consumes: `repack.Detect`, `repack.Pack` (Task 1).
- Produces: `dataSample.RepackRatio float64` (packed/original over sampled zip files, 0 when none), `dataSample.RepackMBps float64`, `dataSample.RepackBytes int64`; `techniqueAdvice.Repack bool`, `techniqueAdvice.RepackSaving float64`.

- [ ] Test `TestDecideRepackOnSlowLink`: sample with RepackRatio 0.5, 40 MB repackable, link 1 MB/s => Repack true. `TestDecideNoRepackOnFastLink` (link 100 MB/s, RepackMBps 2) => false. `TestDecideNoRepackWhenRatioAbove085` => false. `TestDecideNoRepackWhenTiny` => false.
- [ ] Run tests. Expected: FAIL.
- [ ] Implement: sample up to 3 zip-based files (<= 8 MB each) through `Pack` in memory, measure ratio and MB/s; rule: `saving = RepackBytes*(1-RepackRatio)`, enable when `saving/RepackBytes >= 0.15` and `RepackBytes/RepackMBps < saving/linkMBps` (unknown link: use the 1 MB/s end of `unknownLinkGrid`, show it in the Reason). Reason text states receiver needs the same version.
- [ ] Run tests. Expected: PASS. Commit.

### Task 3: stage on send, restore on receive

**Files:** Create `repack_stage.go`, `repack_stage_test.go`; modify `app.go` (`StartSendWith`), `transfer.go`.

**Interfaces:**
- Consumes: Task 1 API, `techniqueAdvice.Repack` (Task 2).
- Produces: `func stageRepack(paths []string) (staged []string, cleanup func(), err error)`; `func restoreRepacked(dir string, files []string) []string` (returns files it could not restore).

- [ ] Test `TestStageReplacesOnlyPackableFiles` (xlsx + jpg => only xlsx staged, jpg path unchanged), `TestStageCleanupRemovesTemp`, `TestStageFallsBackOnCorruptZip`.
- [ ] Test `TestRestoreKeepsPackOnFailure` (corrupt `.crocpack` stays, listed in the return value).
- [ ] Test `TestRepackedTransferEndToEnd` in `backend_test.go` style: local relay, send an xlsx with Repack on, receiver ends with a valid xlsx with the original name and equal member contents, no `.crocpack` left.
- [ ] Run `go test -run "Stage|Restore|RepackedTransfer" -count=1 .`. Expected: FAIL.
- [ ] Implement; `StartSendWith` stages only when `tech` request carries Repack, registers cleanup in `transferManager.finish` and on early error; receiver restores after success and renames to the original name stored in the pack header.
- [ ] Run tests. Expected: PASS. Commit.

### Task 4: UI, docs, bindings

**Files:** Modify `frontend/src/api.ts`, `components/live/TechniquePicker.tsx`, `i18n/locales/vi.json`, `en.json`, `autotech.test.ts`; regenerate `frontend/bindings`; update `README.md`, `release/HUONG-DAN.txt`.

**Interfaces:** Consumes `techniqueAdvice.repack`, `repackSaving` (Task 2).

- [ ] Add `repack`, `repackSaving` to `TechniqueAdvice` in `api.ts`; picker shows a line "Giải nén rồi nén lại: tiết kiệm ~X MB, máy nhận cần cùng phiên bản" and a checkbox defaulting to the advice.
- [ ] vitest `formatRepackSaving` returns "~12 MB" and hides the line when saving < 1 MB.
- [ ] `wails3 generate bindings -clean=true -ts -d frontend/bindings`; `npm --prefix frontend test`; `npm --prefix frontend run build`.
- [ ] Verify the picker with Playwright `browser_snapshot` (no screenshot). Commit.

### Final

- [ ] `go vet ./...`, `go test -count=1 .`, `go test ./repack/ -count=1`, `graphify update .`.
- [ ] Live check with `TestLiveRelayRepeatedTransfers`-style run over the Azure relay using the xlsx from `croc-test-office`; record wire bytes with and without repack.
- [ ] Build with `scripts\release.ps1` as v0.8.0 (public + private, Linux via WSL Ubuntu-24.04); push only when the user asks.
