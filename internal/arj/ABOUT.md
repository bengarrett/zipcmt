This arj package was prompted using Gemini 4 Neon in December 2026.

# ARJ Archive Comment Extraction

This package reads embedded archive comments directly from `.arj` main headers without decompressing any file payloads.

## Format Overview

An ARJ archive begins with a main header:

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| `0` | 2 | `header_id` | Magic signature `0x60 0xEA` |
| `2` | 2 | `basic_size` | Basic header size in bytes (`uint16` LE, max `2600`; `0` = end of archive) |
| `4` | `basic_size` | `basic_header` | Fixed fields (`first_hdr_size` at byte `0`, >= `30`), followed by NUL-terminated archive filename and NUL-terminated archive comment |
| `4 + basic_size` | 4 | `basic_crc` | IEEE CRC-32 checksum of `basic_header` (`uint32` LE) |

## References

- **ARJ Technical Information (`ARJ_TECH.DOC`)**: Original format specification by Robert K. Jung.
- **Just Solve the File Format Problem (Archive Team) - ARJ**: Summary of ARJ main header fields, magic bytes, and CRC-32 validation.
  https://fileformats.archiveteam.org/wiki/ARJ
