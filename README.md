# lazydocker2

`lazydocker2` is a fork of [lazydocker](https://github.com/jesseduffield/lazydocker),
the terminal UI for managing Docker and Docker Compose environments.

It preserves the familiar lazydocker workflow while making selected usability
fixes available independently of upstream releases.

## Changes from upstream

- Main-panel tabs remain clickable and receive focus when selected with the mouse.
- The selected resource remains highlighted while viewing its details or using
  search and filters.
- Search in the main panel scans all loaded content, not only the text currently
  visible in the terminal.
- Search and filter prompts identify their target, and the corresponding panel
  remains visually active.
- Clicking another panel or switching tabs clears the current main-panel search.
- The main panel has a predictable fullscreen toggle for focused viewing and
  easier terminal text selection.

`/` is contextual: it filters the focused side panel or searches the focused main
tab. Press `Enter` to confirm a search and move to the next result, `n`/`N` to move
forward/backward, and `Esc` to clear it.

Press `z` while the main panel is focused to enter fullscreen, and `z` again to
restore the previous layout.

## Requirements

- Docker Engine with API 1.40 or newer (Docker 19.03+); on servers use a
  currently supported, patched Docker release
- Docker Compose >= 1.23.2 (optional)

## Installation

### Quick install (Linux, macOS)

From a checkout of this repository, pass the release tag you want to install.
Replace `vX.Y.Z` with a tag from the Releases page.

```sh
sh scripts/install.sh vX.Y.Z
"$HOME/.local/bin/lazydocker2"
```

The installer checks the archive against the release's SHA-256 manifest before
extracting it. It installs without administrator privileges. Set `DIR` to
choose another installation directory; one that other users can write to is
refused. The last line of output says whether the archive was also compared
with a digest you supplied (see [Security and server deployment](#security-and-server-deployment)).

### Other platforms

Binaries for all platforms, including Windows, are available on the
[Releases](https://github.com/EugenePixelpelx/lazydocker2/releases) page.

`lazydocker2` reads the same config file as lazydocker, and both can be installed
side by side.

### Building from source

Install the Go version in `go.mod` or a newer supported version and run:

```bash
GOFLAGS=-mod=vendor go build -o lazydocker2 .
./lazydocker2
```

## Maintaining dependencies

Run `go mod tidy` and `go mod vendor` after editing dependencies. The local
`gocui` changes live in `third_party/gocui` and are included by vendoring.
Run `go test -mod=readonly github.com/jesseduffield/gocui` to test those changes.

CI runs `govulncheck` on pull requests, before releases, and daily. It also
queries OSV for every module selected by `go list -m all`, including transitive
test/tool dependencies and the upstream version of the locally patched `gocui`.
Run `python3 scripts/audit-modules.py` locally with network access; only
module names and versions are sent to OSV. An audit error fails the check.
Vulnerability databases index modules by path, so they have no records for the
forks published under `github.com/jesseduffield/` (`gocui`, `asciigraph`,
`kill`, `lazycore`); a clean audit says nothing about those.
Update the Go version in `go.mod` and the Go image digests in the Dockerfiles
when adopting Go security patches.

The application uses the permissions of its active Docker context. Give it access
only to daemons you intend to manage. Mounting a Docker socket into a container
gives that container control over the daemon.

## Security and server deployment

Use a specific reviewed release or an internally approved build. Releases older
than v1.0.2 predate these security fixes and are refused by the installer. A clean audit
means no known findings in the database at that time; it is not a guarantee
against unknown defects. Keep the server's Docker Engine, containerd/runc,
Docker CLI/Compose, SSH, OS and terminal emulator patched separately.

For deployment, obtain the archive hash through your approved channel and set
`LAZYDOCKER_SHA256` when running the installer:

```sh
LAZYDOCKER_SHA256=<64 hex digits> sh scripts/install.sh vX.Y.Z
```

A mismatch with either the manifest or archive fails installation, and so does
a variable that is set but empty. Without it the archive is only compared with
the manifest published next to it, which does not help if both were replaced.
GitHub release jobs produce a **draft**, scan every executable, and attest the
archives and manifest. Publish the draft only after the job succeeds. A
downloaded archive can be tied to this repository's release workflow and to
its tag with:

```sh
gh attestation verify lazydocker2_Linux_x86_64.tar.gz --repo EugenePixelpelx/lazydocker2 \
  --signer-workflow EugenePixelpelx/lazydocker2/.github/workflows/cd.yml \
  --source-ref refs/tags/vX.Y.Z
```

For the intended server workflow, log in over SSH and use the server's local
Docker socket under an authorized administrator account. Docker access itself
is privileged; the `-p` project filter is not an authorization boundary.

Remote connections require SSH or verified TLS. Plain TCP, skipped certificate
verification, malformed contexts and missing endpoints fail instead of falling
back to another daemon. The endpoint is chosen exactly like the `docker` CLI
chooses it: `DOCKER_HOST`, then `DOCKER_CONTEXT`, then the current context, then
the default socket. The SDK and Docker subprocesses use the same selected
endpoint. Legacy `DOCKER_API_VERSION` overrides are ignored by both so they can
negotiate a supported version.

The main panel retains at most 10,000 logical lines and 524,288 cells; individual
lines are truncated after 4,096 cells. Search operates on retained history.
Text log views remove terminal control sequences except bounded SGR colors,
tabs and newlines. A sequence that is never finished is shown as plain text,
and colors end with the line that set them, so one line of a container's
output cannot hide or recolor the lines after it. Everything else shown in the
interface (names, labels, environment, commands, process lists, image history)
shows control characters as escapes such as `\n` or `\x1b`, so a value cannot
add a forged line or list row, and bidirectional overrides are removed.
Containers are always listed under the name Docker assigned to them; an
image's `name` label cannot make a container pose as another one. Compose
labels can also be set by whoever builds an image: when several containers
claim the same service, one is shown under the service and the others stay
visible in the containers panel. Containers and images whose ID is not a hex
digest are ignored.

Interactive attach/exec is a full terminal session and should only be used
with trusted containers. Terminal input that is still queued when such a
session ends is discarded before the interface resumes; with
`returnImmediately: true` a late answer from the terminal can still arrive
afterwards. Custom commands and configuration are executable administrative
code and must come from a trusted source.

Configuration and debug logs are created with mode 0600 (POSIX); existing
regular files are tightened too. Writable-by-others configuration directories,
file symlinks, and configuration owned by another user (other than root, or the
invoking user under `sudo`) are rejected. Config writes replace the whole
file atomically. The configuration directory is `CONFIG_DIR` if that variable
is set, otherwise the platform default under `HOME`; when neither gives an
absolute path the program exits instead of reading configuration from the
current directory.
Avoid enabling debug logging on production systems unless needed, because
commands and command output can contain sensitive data. Debug logging is also
switched on by the environment variable `DEBUG=TRUE`, so check what the
session inherits.

## Documentation

- [Configuration](docs/Config.md)
- [Keybindings](docs/keybindings/Keybindings_en.md)
- [Upstream repository](https://github.com/jesseduffield/lazydocker)

## License

This project is licensed under the [MIT License](LICENSE). It includes work
copyrighted by the original lazydocker contributors.
