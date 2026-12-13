This rar package was prompted using Gemini 4 Neon in December 2026.

# RAR Archive Comment Extraction

This package reads uncompressed embedded archive comments from `.rar` archives without decompressing file payloads.

## Supported Generations

- **RAR 1.4** (`RE~^`): reads the uncompressed archive comment following the main header when `MHD_COMMENT` (`0x02`) is set.
- **RAR4 / RAR 1.5 - 4.x** (`Rar!\x1a\x07\x00`): reads uncompressed `COMM_HEAD` (`0x75`) and `NEWSUB_HEAD` (`0x7A`, name `"CMT"`) blocks when compression method is `0x30` (Store). Compressed RAR 3/4 comments are skipped.
- **RAR5 / RAR 5.0+** (`Rar!\x1a\x07\x01\x00`): reads Service Header (type `3`, name `"CMT"`), which RAR5 always stores uncompressed as UTF-8.

## References

- **RAR 5.0 Archive Format**: Official RARLAB technical specification for RAR5 headers, variable-length integers (`vint`), and Service Headers (`CMT`).
  https://www.rarlab.com/technote.htm
- **Just Solve the File Format Problem (Archive Team) - RAR**: Summary of RAR 1.4, RAR4, and RAR5 signatures and block types.
  https://fileformats.archiveteam.org/wiki/RAR
