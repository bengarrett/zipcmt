This arc package was prompted using Gemini 4 Neon in December 2026.

# ARC Archive Comment Extraction

This package reads embedded archive comments from SEA ARC 6.0+ and NoGate PAK `.arc` archives without decompressing file payloads.

## Format Overview

Every record in an ARC archive begins with a 2-byte prefix:

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| `0` | 1 | `header_mark` | Record marker `0x1A` |
| `1` | 1 | `method` | `0` = end of archive, `1..19` = file entry, `20` (`0x14`) = informational record |

### Informational Record (`method == 20`)

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| `2` | 2 | `length` | Record length in bytes (`uint16` LE, includes subtype byte) |
| `4` | 1 | `subtype` | `0` = archive comment, `1` = file comment, `2` = path |
| `5` | `length - 1` | `data` | Uncompressed comment bytes |

## References

- **SEA ARC 6.0 / PAK Format Specification**: Informational record (`0x14`) extension introduced in ARC 6.0 (1989) and NoGate PAK.
- **Just Solve the File Format Problem (Archive Team) - ARC**: Summary of ARC record headers and informational records.
  https://fileformats.archiveteam.org/wiki/ARC_(compression_format)
