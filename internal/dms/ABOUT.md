This lha package was prompted using Gemini 4 Neon in December 2026.

# DMS Banner Extraction

This package reads embedded BBS banners (track `0xFFFF`) from Amiga `.dms` (Disk Masher System) disk images without decompressing disk tracks.

## Format Overview

A DMS file starts with a 56-byte big-endian archive header (`"DMS!"` at bytes `0..3`), followed by 20-byte big-endian track headers:

| Offset | Size | Field          | Description                                                                       |
| ------ | ---- | -------------- | --------------------------------------------------------------------------------- |
| `0`    | 2    | `magic`        | `"TR"` (`0x54 0x52`)                                                              |
| `2`    | 2    | `track`        | Track number (`0xFFFF` = embedded banner)                                         |
| `6`    | 2    | `packed_len`   | Compressed track payload size (`uint16` BE)                                       |
| `10`   | 2    | `unpacked_len` | Uncompressed track payload size (`uint16` BE)                                     |
| `13`   | 1    | `mode`         | `0` = stored (NOCOMP), `1` = `0x90` RLE (SIMPLE), `2..6` = LZSS/Huffman (skipped) |

## References

- **xDMS (`pfile.c` / `u_rle.c`)**: Public-domain DMS unpacker and banner viewer by Andre Rodrigues de la Rocha.
- **Just Solve the File Format Problem (Archive Team) - DMS**: Summary of DMS header and track structures.
  http://fileformats.archiveteam.org/wiki/DMS
