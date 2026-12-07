This lha package was prompted using Gemini 4 Neon in December 2026.

## LHA / LZH Comment Extraction

This package reads embedded comments directly from `.lha` and `.lzh` archive headers without decompressing any file payloads.

### Format Overview

Each entry in an LHA/LZH archive starts with a variable-length header whose format is determined by the **header level** byte at offset `20`:

| Level | Base Header                                             | Comment Location                                                                | Next Entry Offset                                           |
| ----- | ------------------------------------------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| `0`   | `prefix[0] + 2` bytes                                   | Optional NUL-separated suffix inside the filename field (`filename\x00comment`) | `pos + hdrSize + 2 + compSize`                              |
| `1`   | `prefix[0] + 2` bytes + chained 16-bit extended headers | Extended header type `0x3F` (`?`)                                               | `baseEnd + compSize` (`compSize` includes extended headers) |
| `2`   | `uint16(prefix[0:2])` total header bytes                | Extended header type `0x3F` (`?`)                                               | `pos + totalHdr + compSize`                                 |
| `3`   | `uint32(tail[3:7])` total header bytes                  | Extended header type `0x3F` (`?`, 32-bit size chain)                            | `pos + totalHdr + compSize`                                 |

All entries are preceded by a 5-byte compression method identifier at bytes `2..6` (such as `-lh0-`, `-lh5-`, `-lzs-`, `-lz5-`) and terminated by a zero byte (`0x00`) at the end of the archive.

#### Extended Header Layout

- **Levels 1 & 2**: `[1-byte type][data][2-byte LE next_size]` (chain ends when `next_size == 0`).
- **Level 3**: `[1-byte type][data][4-byte LE next_size]` (chain ends when `next_size == 0`).
- Type `0x3F` (`'?'`) carries the uncompressed comment bytes.

### References

- **LHA for UNIX (`header.doc` / `header.doc.euc`)**: Original specification of LHA header levels 0, 1, 2, and 3 and extended header type IDs (`0x3F` comment), maintained by Tsugio Okamoto and Koji Arai.
  https://github.com/jca02266/lha/blob/master/header.doc.euc
- **Lhasa (`lha_file_header.c`)**: Clean-room C implementation and documentation of LHA header parsing, including level 0 NUL-delimited Amiga/DOS comments and level 1-3 extended header chains.
  https://fragglet.github.io/lhasa/
- **Just Solve the File Format Problem (Archive Team) - LHA**: Summary of LHA/LZH header structures, method IDs, and extended header types.
  http://fileformats.archiveteam.org/wiki/LHA
