This wrp package was prompted using Gemini 4 Neon in December 2026.

# Warp v1.1 Banner Extraction

This package reads embedded BBS banners (track `0xFFFF`) from Amiga `.wrp` (Warp v1.1 by SDS Software) disk images without decompressing disk tracks. A single `.wrp` image can contain multiple `0xFFFF` banner blocks (for example, when a second BBS appends its own ad); `ReadAll` walks each 26-byte block header and skips non-banner payloads via `Seek` (or `io.CopyN` for non-seekable streams).

## Format Overview

A Warp v1.1 file is a sequence of chunks, each starting with a 26-byte big-endian header:

| Offset | Size | Field   | Description                                                                             |
| ------ | ---- | ------- | --------------------------------------------------------------------------------------- |
| `0`    | 10   | `magic` | `"Warp v1.1\x00"`                                                                       |
| `10`   | 2    | `track` | Track number (`0xFFFF` = embedded banner; `0..79` = disk tracks)                        |
| `12`   | 4    | `side`  | `"TOP\x00"`, `"BOT\x00"`, or `0xFFFFFFFF` for banner                                    |
| `18`   | 2    | `algo`  | `0` = stored, `1` = 12-bit LZW + `0x90` RLE, `2` = ARC Huffman + `0x90` RLE, `3` = RLE  |
| `20`   | 2    | `crc`   | CRC-16                                                                                  |
| `22`   | 4    | `size`  | Compressed payload length (`uint32` BE)                                                 |

## References

- **libxad (`Warp.c`)**: LGPL-2.1+ Amiga archive unpacker library by Dirk Stoecker.
  https://www.dstoecker.eu/xadmaster.html
- **WinUAE (`archivers/wrp/warp.cpp`)**: Reference Warp v1.1 unpacker based on `libxad`.
  https://github.com/tonioni/WinUAE/blob/master/archivers/wrp/warp.cpp
