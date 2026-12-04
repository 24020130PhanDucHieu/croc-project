# Adaptive chunk compression for croc-desktop: design

Written for: the project owner (final-term course project) and whoever implements it.

## Intent and why

Make file transfer faster by deciding, per chunk, whether to compress and with which codec, instead of croc's fixed behavior. Prove the gain with a repeatable benchmark on a simulated slow network. The owner sends arbitrary file types over LAN, wifi and between distant places.

## What croc v11.5.4 does today (verified in `croc-desktop/third_party/croc/src`)

- `compress/compress.go`: the only codec is `flate.HuffmanOnly` (entropy coding, no repeated-string matching), so compressible data shrinks little.
- `croc/croc.go:1371-1391`, `file_preparation.go:56-65`: one decision per FILE, sampled from the first 256 KiB; "incompressible" if deflate output is not below 98% of input. Result is `FileInfo.IsCompressed`, sent to the peer. A file that is compressible at the start and not later (or the reverse) is misjudged for its whole length.
- `croc.go:3830-3909` (`sendData`): chunks are `TCP_BUFFER_SIZE/2` = 32 KiB; compress, encrypt (AEAD), send.
- `croc.go:3860-3871`: the upload limiter (`--throttleUpload`) counts raw bytes read, before compression. Compression therefore never shortens a throttled transfer, so it cannot be used to measure compression gains.
- Compression never considers link speed. On a fast link it wastes CPU; on a slow link it under-compresses.
- `croc.go:1397-1400` (`peerPerFileCompression`): the protocol already negotiates a capability with older peers. The new frame format reuses this pattern.

## Goals

1. Per-chunk codec choice among: stored, Huffman (legacy), s2 (LZ4-class, very fast), zstd fastest level.
2. The choice minimizes estimated time per raw byte, `1/C_codec + ratio_codec/L`, using measured compress speed `C`, measured ratio, and measured link rate `L` (EWMA).
3. Interoperate with stock croc v11.5.4: when the peer lacks the new capability, behave exactly as before.
4. A wire-level benchmark (throttling TCP proxy) comparing: stock croc, `--no-compress`, and adaptive, across file types and link speeds.
5. Show per-transfer stats (raw bytes, wire bytes, codec mix) in the GUI.

## Non-goals

- Changing encryption, PAKE, relay or resume logic.
- Replacing the file-level `IsCompressed` flag for peers without the new capability.
- Real-network (two machine) measurement is out of the automated scope; the report states that results are simulated.

## Anti-goals

- Any case where adaptive is slower than `--no-compress` by more than measurement noise on incompressible data.
- Breaking transfers with stock croc.

## Approaches considered

- A. Swap the algorithm only (zstd/s2 instead of Huffman). Simple, but still compresses blindly.
- B. Controller only, keep flate. Matches "decide which chunk to compress", but flate Huffman-only ratios are poor.
- C. Controller choosing among several codecs, plus benchmark. **Chosen by the owner** (recommended): strongest thesis, handles every link speed.

## Decisions made by the owner

Approach C; use the repo's Go app (Wails GUI, croc-desktop) as the front end; simulate the network at wire level, not with `--throttleUpload`; keep real two-machine measurement optional.

## Calls made by the planner (not yet approved)

- Use `github.com/klauspost/compress` for s2 and zstd if already in `go.mod` (to be verified; avoids adding a dependency).
- 1-byte codec header per chunk, enabled only when the peer advertises the capability.
- Probe every 64th stored chunk to refresh the ratio estimate.

## Left to the builder

Exact EWMA constants, benchmark dataset sizes, and chart format for the report.
