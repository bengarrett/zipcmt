This zoo package was prompted using Gemini 4 Neon in December 2026.

# ZOO Archive Comment Extraction

This package reads embedded archive comments directly from `.zoo` archives without decompressing any file payloads.

## Format Overview

A ZOO archive begins with a fixed header (34 bytes in ZOO 1.x, 42 bytes in ZOO 2.0+):

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| `0` | 20 | `text` | ASCII banner (e.g. `ZOO 2.10 Archive.\x1a`) |
| `20` | 4 | `zoo_tag` | Magic signature `0xFDC4A7DC` (uint32 LE) |
| `24` | 4 | `zoo_start` | Byte offset of first directory entry (int32 LE) |
| `28` | 4 | `zoo_minus` | Consistency check (`-zoo_start`, int32 LE) |
| `32` | 2 | `major_ver`, `minor_ver` | Minimum version required to extract |
| `34` | 1 | `type` | Archive header type (ZOO 2.0+, when `zoo_start >= 42`) |
| `35` | 4 | `cmt_pos` | File offset of the uncompressed archive comment (int32 LE, `0` if none) |
| `39` | 2 | `cmt_len` | Length of the archive comment in bytes (uint16 LE, `0` if none) |
| `41` | 1 | `vdata` | Generation/versioning flags |

## References

- **ZOO 2.10 Source (`zoo.h` / `zooio.h`)**: Original format definition by Rahul Dhesi.
  https://github.com/troglobit/zoo
- **Just Solve the File Format Problem (Archive Team) - Zoo**: Summary of ZOO header fields, magic tag, and archive comment pointers.
  https://fileformats.archiveteam.org/wiki/Zoo
