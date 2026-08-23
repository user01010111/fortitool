---
name: fortios-firmware
description: Use the fortitool CLI to decrypt and unpack supported Fortinet FortiOS firmware layers and config-backup secrets. Use when the user has an authorised ".out" image, needs to work with flatkc/rootfs.gz or a supported firmware volume, wants to inspect a PKCS#7 ".x" signature or datafs directory, or wants to decrypt a `set <field> ENC <base64>` value.
---

Only ever run this against firmware or config backups the user owns or is
explicitly authorized to analyze (their own hardware, an authorized
pentest/research engagement). Refuse or ask first if that's unclear.

## Get the binary

Check `fortitool -h` first. If not on PATH:

```sh
go install github.com/mosajjal/fortitool/cmd/fortitool@latest
```

or build from source (`git clone https://github.com/mosajjal/fortitool && cd fortitool && CGO_ENABLED=0 go build -o fortitool ./cmd/fortitool`).

## Commands

| Command | Does |
|---|---|
| `fortitool decrypt -o OUTDIR image.out` | Full pipeline through a supported disk and rootfs layout; try this first for a firmware image |
| `fortitool l1 -o out.img image.out` | Outer XOR layer only |
| `fortitool rootfs -o rootfs.dec flatkc rootfs.gz` | Decrypt the rootfs body without extracting it |
| `fortitool unpack -o outdir archive.tar.xz` | Extract tar, gzip-wrapped tar, or XZ-wrapped tar |
| `fortitool pkg scan datafs/` | Classify files in a directory, find PKCS#7 signatures |
| `fortitool pkg inspect --content payload sig.x` | Verify signer integrity against a detached payload; certificate trust is not established |
| `fortitool config decrypt --stdin` | Decrypt a config-backup `ENC` secret without exposing it in argv |
| `fortitool config decrypt --file ciphertext.txt` | Decrypt a config-backup `ENC` secret from a file |

Implemented crypto and layout variants are auto-detected; unsupported inputs
fail rather than requiring a version or CPU architecture flag. Run
`fortitool <command> -h` for the exact flags, behaviour notes, and worked
examples before using a command.

**Flags must precede positional arguments** (`fortitool decrypt -o outdir
image.out`, not `fortitool decrypt image.out -o outdir` -- Go's flag
parser doesn't permute argv).

## Notes

- `decrypt` discovers supported ext filesystems in raw MBR-partitioned,
  qcow2, and known fixed-offset disk layouts. Its output directory must not
  already exist and is published only after the complete pipeline succeeds.
- The qcow2 reader accepts selected v2/v3 sparse, compressed, and zero-cluster
  layouts. Modified XZ handling is limited to one stream, one block, a SHA-256
  check, and all four expected checksum placeholders.
- `decrypt` and `unpack` publish private output directories (mode 0700).
  Standalone `l1` and `rootfs` outputs are new private files (mode 0600).
  Recovered key material is redacted unless `--show-keys` is explicitly used.
- `rootfs` writes the decrypted body without extracting it. The result may be
  a gzip-wrapped tar or an XZ-compressed ext filesystem; use `decrypt` for the
  full supported pipeline.
- `config decrypt` auto-detects two known key families and two plaintext
  layouts. An unrecognised layout is reported on stdout and returns status 0.
- Prefer `config decrypt --stdin` or `--file` so ciphertext does not appear
  in process listings or shell history. Direct argv input is retained only
  for compatibility; select exactly one source. Input is limited to 1 MiB,
  trimmed at its ends, and rejected if empty or if internal whitespace remains.
- `pkg inspect --content` requires at least one `SignerInfo` and every signer
  must validate against the supplied payload. It uses certificates embedded in
  the wrapper but does not build or validate a certificate trust chain.
- Displayed paths, errors, and recovered text escape terminal control
  characters. Review any printed command suggestion before running it.
- Status 0 means success, including already-cleartext inputs and the documented
  unrecognised-config-layout case. Status 1 is a runtime, parse, extraction, or
  cryptographic failure. Status 2 is an invalid flag, command, or arity.
