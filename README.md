# zipcmt

[![Go Reference](https://pkg.go.dev/badge/github.com/bengarrett/zipcmt/app.svg)](https://pkg.go.dev/github.com/bengarrett/zipcmt/app)

Zipcmt is a super-fast batch archive comment viewer and extractor.

- Support for ZIP, ARC/PAK, ARJ, LHA/LZH, RAR, DMS, WRP, and ZOO archives.
- On modern hardware zipcmt handles many thousands of archives per second.
- Comments convert to Unicode text for easy viewing or web hosting.
- Or, leave comments as-is in their original CP437, ISO-8859, or ShiftJIS text encodings.
- Rarely see duplicate comments to avoid those annoying lists of identical site adverts.
- Copy the source file last modification dates over to the saved comments.
- Tailored for all terminal platforms.
- Images with multiple banners such as Warp, will export.

## Downloads

Zipcmt is a portable app for most platforms with no installation requirement.

**[You can also use it in your browser](https://bengarrett.github.io/zipcmt/)**.

### [Download the latest release](https://github.com/bengarrett/zipcmt/releases/latest/)

Or grab the latest release for • [Windows](https://github.com/bengarrett/zipcmt/releases/latest/download/zipcmt_windows.zip) • [macOS](https://github.com/bengarrett/zipcmt/releases/latest/download/zipcmt_apple_silicon.gz) • [Linux](https://github.com/bengarrett/zipcmt/releases/latest/download/zipcmt_linux.gz) •

There is also a [legacy edition](https://github.com/bengarrett/zipcmt/releases/download/v1.3.10/zipcmt_Windows_Intel.zip) for use on Windows 7 and 8.

#### Windows Performance

The out of the box performance on Windows is poor due to the default Defender Antivirus real-time protection.
A scan of 10,000 zip files **should take one or two seconds**, but with the real-time protection active it **will take minutes**!
To fix this, either:

- Temporarily disable **Virus & threat protection, Real-time protection** in Windows Security
- [Create **Windows Security Exclusions**](https://support.microsoft.com/en-us/windows/add-an-exclusion-to-windows-security-811816c0-4dfd-af4a-47e4-c301afe13b26) for the folders to be scanned before running zipcmt

## Example usage

#### Scan and print the comments

```sh
$ zipcmt testdata/

#  ── testdata/test-with-comment.zip ───────┐
#    This is an example test comment for zipcmt.
#
# Scanned 4 archives and found 1 unique comment
```

#### Only print the comments

```sh
$ zipcmt --quiet testdata/

#   This is an example test comment for zipcmt.
```

#### Scan specific archive formats

```sh
$ zipcmt --scan=lha,zoo testdata/

# Scanned 4 archives and found 4 unique comments
```

#### Scan and save the comments

Linux, Apple...

```sh
$ zipcmt --noprint --save=~ testdata/

# Scanned 4 archives and found 1 unique comment

$ cat ~/test-with-comment-zipcomment.txt

#   This is an example test comment for zipcmt.
```

Windows PowerShell

```powershell
PS> zipcmt.exe --noprint --save='C:\Users\Ben\Documents' .\testdata\

# Scanned 4 archives and found 1 unique comment

PS> type 'C:\Users\Ben\Documents\test-with-comment-zipcomment.txt'

#   This is an example test comment for zipcmt.
```

## Usage

![Usage screenshot on Windows](docs/usage.jpg)

## Usages online

Reddit user [Iron_Slug](https://www.reddit.com/user/Iron_Slug/) in [r/bbs](https://www.reddit.com/r/bbs/) created a [huge online collection of BBS ads](https://www.ipingthereforeiam.com/bbs/gallery/zip/), many of which were captured using zipcmt.

The website Defacto2 has [a large collection of uncurated BBS ads](https://defacto2.net/f/b428b6e) also captured using zipcmt.

## Limitations

The following archives with comments are not supported:

- ACE archives compress comments using an undocumented codec.
- ARC archives introduced comments from version 6+ in around 1989.
- DMS support only works with images using simple, quick, medium, or no compression.
- RAR v3 and RAR v4 as the comments were often compressed in the archive.
- WRP images only support banners in version v1.1.
- ZOO v1 only supports per-file comments.

## Extra credits

Archive and disk image format references used:

- **DMS**: [xDMS](https://gitlab.com/heikkiorsila/xdms) by Andre Rodrigues and maintained Heikki Orsila.
- **LHA / LZH**: [LHa for UNIX](https://github.com/jca02266/lha/), and also [Lhasa](https://lhasa.soulsphere.org/) by Simon Howard.
- **RAR**: [RAR 5.0 Archive Format](https://www.rarlab.com/technote.htm).
- **WRP**: [libxad](https://www.dstoecker.eu/xadmaster.html) by Dirk Stoecker, and also [WinUAE](https://github.com/tonioni/WinUAE/).
- **ZOO**: [Zoo 2.1](https://github.com/troglobit/zoo) by Rahul Dhesi.

And the [Archive Team](https://fileformats.archiveteam.org/wiki/Main_Page).
