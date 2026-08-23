# fortitool

A Go command and library for decrypting and unpacking selected Fortinet
FortiOS firmware and configuration formats. The implemented paths include
the outer XOR layer, several rootfs crypto families, selected raw and qcow2
disk layouts, tar/gzip/XZ archives, PKCS#7 detached signatures, and two
config-secret families. Format detection does not require a version, model,
or CPU architecture flag.

The command can be built as a single static binary. Its implemented format
paths are pure Go, so it does not need `openssl`, `xz`, `tar`,
`mount`/`debugfs`, `7z`, `binwalk`, `vmlinux-to-elf`, or Python at runtime.

Historically, decrypting one firmware image meant picking the right tool
out of several version-specific ones (`forticrack`, `fgx`, `forticrack_v8`,
`decrypt-fortigate-rootfs`, ...) and chaining OS binaries by hand.
`fortitool` combines its implemented paths behind one command.

## Install

```sh
go install github.com/mosajjal/fortitool/cmd/fortitool@latest
```

Or build from source:

```sh
git clone https://github.com/mosajjal/fortitool
cd fortitool
CGO_ENABLED=0 go build -o fortitool ./cmd/fortitool
```

`CGO_ENABLED=0` matters if you want the fully-static binary this project
promises — without it, Go links against glibc for the (unused) net
resolver. Verify with `file fortitool` (should say "statically linked") or
`ldd fortitool` (should say "not a dynamic executable").

## Usage

```sh
fortitool decrypt -o outdir image.out          # full pipeline, one command
fortitool l1 -o out.img image.out              # outer XOR layer only
fortitool rootfs -o rootfs.dec flatkc rootfs.gz # rootfs crypto layer only
fortitool unpack -o outdir archive.tar.xz       # tar archive extraction
fortitool pkg inspect --content payload sig.x  # verify a PKCS#7 signature
fortitool pkg scan datafs/                     # classify files, find sigs
fortitool config decrypt --stdin < secret.txt  # config-backup ENC secret
fortitool config decrypt --file secret.txt     # file input without argv exposure
```

Every command has a full description, flags, and examples via
`fortitool <command> -h` (or run `fortitool -h` for the command list).
Flags must precede positional arguments — Go's `flag` package doesn't
permute argv the way getopt does.

For config secrets, prefer `--stdin` or `--file` so the ciphertext does
not appear in process listings or shell history. The direct
`fortitool config decrypt <base64-blob>` form remains available only for
compatibility, and exactly one of the three input sources is accepted. Input
is limited to 1 MiB and must contain one non-empty base64 value without
internal whitespace.

With `pkg inspect --content`, verification succeeds only when the wrapper
contains at least one signer and every `SignerInfo` validates against the
payload. This proves cryptographic integrity using the certificates embedded
in the PKCS#7 wrapper; it does not validate their trust chains to a trusted
root CA.

Output commands do not merge into or overwrite an existing destination.
`l1` and `rootfs` publish new files with mode 0600; `decrypt` and `unpack`
stage a complete tree before publishing it with mode 0700. Recovered key
material is redacted unless `--show-keys` is explicitly requested.

## Implemented formats and evidence

| Surface | Implemented scope | Repository evidence | Acceptance gap |
|---|---|---|---|
| L1 outer layer | Known-plaintext XOR recovery and already-cleartext detection | Generated little- and big-endian, round-trip, missing-key, and invalid-key-length tests | No public product-line or release compatibility matrix |
| Rootfs AES-CTR | Known seed/RSA families and two payload field orderings | Generated round trips, candidate selection, envelope/hash, and ambiguity rejection | No public real-firmware or cross-architecture acceptance record |
| Rootfs ChaCha body | Implemented rotation splits | Generated round trip and aligned seed-window tests | Signed body hash remains undecoded; cross-family selection remains open |
| Rootfs FORT/modified RC4 | Implemented stream variants with fixed-width 32-bit arithmetic | Generated round trips and a defined Linux/386 test gate | No public release or model acceptance record |
| qcow2 reader | Selected v2/v3 sparse, compressed, and zero-cluster layouts; unsupported backing and feature families are rejected | Generated layout, span, allocation, reserved-bit, and fuzz cases | No real VM image or cross-platform runtime acceptance |
| ext reader | Selected classic-map and extent layouts with bounded discovery and triple-indirect mapping | Generated ext2/3/4, extent, indirect, partition, limit, and extraction cases | Not general ext2/3/4 compatibility; file-mode fidelity is not preserved |
| tar/gzip and XZ/tar | Strict stream/trailer validation and confined extraction; one modified-XZ shape with a single stream, single block, SHA-256 check, and four checksum placeholders | Generated success, truncation, corruption, link, collision, publication, near-miss, boundary, and resource tests | No arbitrary-archive or broader modified-XZ compatibility claim |
| PKCS#7 detached signatures | Every present signer must validate against supplied content | Generated parser, signer, algorithm, and CLI-status tests | Certificate-chain trust is not established |
| Config secrets | Two known key families and two plaintext layouts | Generated fixed-width, variable-length, malformed-input, and CLI-source tests | Not a claim of compatibility with every release or field |

Source inspection and generated tests establish the implemented paths above.
Builds and compile-only cross-builds add build evidence, not real-input or
platform-runtime acceptance.

`decrypt` searches MBR partitions, a raw filesystem at byte offset 512,
selected fixed offsets, and supported qcow2 partitions for a readable ext
filesystem. A decrypted rootfs may be a gzip-wrapped tar or an XZ-compressed
ext filesystem; the command handles those two paths subject to the limits in
the table.

## Config-secret keys

`fortitool config decrypt` implements two known config-secret key families:

* **Legacy:** the AES-128 key published with CVE-2019-6693.
* **Trailer-marked:** an AES-256-CBC family selected by its unencrypted
  eight-byte trailer.

Within each family the parser recognises a fixed 144-byte plaintext layout
and a variable-length PKCS#7-padded layout. Generated tests exercise those
combinations; they do not establish a release-wide compatibility boundary.

Practical consequence either way: **a FortiOS config backup should be
treated as plaintext-adjacent.** Don't post one to forums or ticket
systems, and use the optional `private-data-encryption` passphrase
feature if a backup may travel.

## How the auto-detection works

Rather than requiring a version/architecture flag, `fortitool` can locate the
32-byte seed and 270-byte obfuscated RSA public key FortiOS hides in the
kernel by testing whether candidate material decrypts to the expected ASN.1
DER prefix. The implemented scanner covers XOR and ChaCha20 obfuscation,
several key-derivation splits, and contiguous or near-contiguous layouts
without disassembling anything
(no objdump/miasm/Ghidra needed). The same idea locates the outer L1 XOR
key via a known-plaintext attack, and picks the rootfs body cipher
(AES-CTR / FORT-RC4 / modified-RC4) by trying each against a probe and
checking for the gzip magic bytes in the output.

## Package layout

```
internal/l1            outer .out XOR cipher (known-plaintext attack)
internal/kernelpayload  flatkc -> decompressed kernel bytes
internal/rootfscrypto   seed/RSA-key scanner + implemented rootfs body ciphers
internal/qcow2          read-only qcow2 (VM disk) reader
internal/diskimage      read-only ext2/ext3/ext4 (MBR partitions, fixed-offset
                        volumes, extent-mapped inodes, ExtractAll dump)
internal/archive        tar/gzip/xz unpacking (stdlib + pure-Go xz)
internal/pkcs7          PKCS#7 SignedData parse + detached-signature verify
internal/configsecret   config-backup ENC secret decrypt, two key families
cmd/fortitool           CLI wiring the above into the commands above
```

Repository tests use synthetic, locally generated fixtures such as self-signed
certificates, hand-built filesystem images, and round-trip crypto vectors. No
firmware is needed to run them. Run `go test ./...`.

## Acknowledgments

`fortitool` exists because several researchers already did the hard part —
finding and documenting these crypto schemes in the first place. Every
algorithm below is a from-scratch Go reimplementation written from reading
their public writeups/source (not copied code — several of these projects
are GPL-licensed, which this MIT-licensed project doesn't inherit from
because no source was copied — but full credit is owed regardless):

- **[BishopFox/forticrack](https://github.com/BishopFox/forticrack)** (GPL-3.0) —
  the L1 `.out` known-plaintext attack this project's `internal/l1` is a
  reimplementation of, plus the original writeups
  ["Breaking Fortinet Firmware Encryption"](https://bishopfox.com/blog/breaking-fortinet-firmware-encryption)
  and ["Further Adventures in Fortinet Decryption"](https://bishopfox.com/blog/further-adventures-in-fortinet-decryption)
  (ChaCha20 rootfs scheme, 7.4.1–7.4.3).
- **[hacefresko/forticrack_v8](https://github.com/hacefresko/forticrack_v8)** —
  the FortiOS 8.0 FORT-RC4 rootfs cipher (both FGT/FFW silicon variants)
  `internal/rootfscrypto`'s `fortRC4` is based on.
- **[hackintoanetwork/fgx](https://github.com/hackintoanetwork/fgx)** (GPL-3.0) —
  the FortiOS 7.6.x modified-RC4 rootfs cipher, and the disassembly-free
  seed/RSA-key scanning approach (contiguous + near-contiguous layouts)
  this project's scanner extends.
- **[noways-io/fortigate-crypto](https://github.com/noways-io/fortigate-crypto)** (Apache-2.0) —
  the original C reference for the 7.4.2/7.4.3 x86_64 ChaCha20 rootfs
  key-derivation splits.
- **[RandoriSec](https://blog.randorisec.fr/fortigate-rootfs-decryption/)** —
  the stripped-kernel rootfs decryption approach used by the implemented
  AES-CTR path.
- **[gquere/CVE-2019-6693](https://github.com/gquere/CVE-2019-6693)** — the
  original disclosure and reference decryptor for the legacy config-secret
  AES-CBC scheme `internal/configsecret` implements.
If you're one of the people behind these projects and want different
attribution, open an issue.

## Legal / responsible use

Only use this against firmware for hardware you own, for security research
or interoperability purposes. Fortinet's EULA contractually prohibits
reverse engineering; the DMCA §1201 security-research exemption (in the
US) covers good-faith research on lawfully-owned devices. Don't
redistribute firmware images or derived keys, and don't run this against
anything you don't own or have explicit authorization to test.

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
for generated-fixture rules, required checks, and evidence labels. Do not
commit or attach firmware, configuration backups, extracted payloads, keys,
secrets, or identifying logs.

## License

MIT — see [LICENSE](LICENSE).
