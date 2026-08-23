// Command fortitool decrypts and unpacks supported FortiOS firmware and
// configuration formats. The implemented paths are pure Go and auto-detected;
// building with CGO_ENABLED=0 produces a static binary.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

// command describes one subcommand for the top-level help listing and
// dispatch table.
type command struct {
	name    string
	summary string
	run     func(ctx context.Context, args []string) error
}

var commands = []command{
	{"decrypt", "full pipeline: .out -> L1 decrypt -> disk discovery -> rootfs unpack", cmdDecrypt},
	{"l1", "outer .out XOR layer only (known-plaintext attack)", cmdL1},
	{"rootfs", "rootfs.gz crypto layer only, implemented variants auto-detected", cmdRootfs},
	{"unpack", "generic archive unpack: gzip+tar or xz+tar -> directory", cmdUnpack},
	{"config", "decrypt a config-backup `ENC <base64>` secret field", cmdConfig},
	{"pkg", "inspect/verify FortiGuard sub-component PKCS#7 signatures", cmdPkg},
}

func main() {
	os.Exit(runCLI(context.Background(), os.Args[1:]))
}

func runCLI(ctx context.Context, args []string) int {
	if len(args) < 1 {
		printTopLevelHelp(os.Stdout)
		return 2
	}
	cmd := args[0]
	cmdArgs := args[1:]

	if cmd == "-h" || cmd == "--help" {
		printTopLevelHelp(os.Stdout)
		return 0
	}
	if cmd == "help" {
		if len(cmdArgs) != 0 {
			fmt.Fprintln(os.Stderr, "fortitool: usage: fortitool help")
			return 2
		}
		printTopLevelHelp(os.Stdout)
		return 0
	}
	if cmd == "--version" || cmd == "version" {
		if len(cmdArgs) != 0 {
			fmt.Fprintln(os.Stderr, "fortitool: usage: fortitool version")
			return 2
		}
		fmt.Println("fortitool", version)
		return 0
	}

	for _, c := range commands {
		if c.name != cmd {
			continue
		}
		if err := c.run(ctx, cmdArgs); err != nil {
			fmt.Fprintf(os.Stderr, "[-] %s\n", terminalText(err.Error()))
			var usage *usageError
			if errors.As(err, &usage) {
				return 2
			}
			return 1
		}
		return 0
	}

	fmt.Fprintf(os.Stderr, "fortitool: unknown command %q\n\n", cmd)
	printTopLevelHelp(os.Stderr)
	return 2
}

type usageError struct {
	err error
}

func (e *usageError) Error() string {
	return e.err.Error()
}

func (e *usageError) Unwrap() error {
	return e.err
}

func usage(err error) error {
	return &usageError{err: err}
}

func usagef(format string, args ...any) error {
	return usage(fmt.Errorf(format, args...))
}

func printTopLevelHelp(w io.Writer) {
	fmt.Fprintf(w, `fortitool %s -- FortiOS firmware decryption and unpacking

WHAT THIS IS
  fortitool implements selected firmware crypto, disk, filesystem, archive,
  signature, and config-secret paths in pure Go. Implemented variants are
  auto-detected without a version, model, or architecture flag. A
  CGO_ENABLED=0 build is static; see the README for format boundaries,
  generated-test evidence, and remaining acceptance gaps.

USAGE
  fortitool <command> [flags] [arguments]

  IMPORTANT: flags must come BEFORE positional arguments (Go's flag
  package does not permute argv like getopt does), e.g.:
    fortitool decrypt -o outdir image.out        (correct)
    fortitool decrypt image.out -o outdir        (WRONG: -o is ignored)

COMMANDS
`, version)
	for _, c := range commands {
		fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
	}
	fmt.Fprint(w, `
Run 'fortitool <command> -h' for a full description, flags, and examples
for that command.

EXIT CODES
  0  success
  1  ran, but failed (e.g. no valid key found, file not found, bad input)
  2  usage error (unknown command / missing required argument)

See the README for implemented formats, repository evidence, and acceptance
gaps. Generated tests and builds are not real-input compatibility evidence.
`)
}
