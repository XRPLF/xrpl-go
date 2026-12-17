# Install confidential helpers

Install this optional module when you need confidential builders or cryptographic helpers. Normal wallet signing and confidential transaction models remain in [core](/docs/installation).

The versioned commands below use core `v0.4.0` and confidential `v0.2.0`. Earlier releases use the previous `github.com/Peersyst/xrpl-go` module path. To work on an unreleased checkout, use the [development workspace](#development-workspace).

## Add confidential helpers

```bash
go get github.com/XRPLF/xrpl-go/confidential@v0.2.0
```

Go also selects the required core module. You do not need a separate core installation command.

Import the packages you need:

```go
import (
	"github.com/XRPLF/xrpl-go/confidential/builder"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)
```

After adding imports, run `go mod tidy` to record the dependencies and checksums used by your application.

### Native build requirements

The helpers use cgo to call `XRPLF/mpt-crypto`. Native operations require:

- Go `1.26.12` or later.
- `CGO_ENABLED=1`.
- Linux or macOS, on `amd64` or `arm64`.
- A C/C++ compiler and linker toolchain. On Linux, the linker also needs the system zlib development library.

For example, Ubuntu uses `build-essential` and `zlib1g-dev`. On macOS, install the Xcode command-line tools.

```bash
CGO_ENABLED=1 go build ./...
```

The module includes headers and static libraries for all four supported targets. Users do not need Conan or a separate `mpt-crypto` installation. `go get` does not install a compiler. Cross-compilation requires a matching target toolchain.

With cgo disabled, or on an unsupported target, the packages still build. Native cryptographic operations return `mptcrypto.ErrCgoRequired`. This fallback does not provide a pure-Go implementation of the cryptography. You can still recover an encryption keypair with `elgamal.DeriveKeypair(seed)` in pure Go. Use a dedicated family seed separate from the wallet signing seed.

### Troubleshoot the build

| Symptom | Check |
| --- | --- |
| `mptcrypto.ErrCgoRequired` | `go env CGO_ENABLED GOOS GOARCH`, supported targets, and build tags |
| Compiler not found | Install the C/C++ toolchain and check `CC`/`CXX` |
| Linux linker cannot find zlib | Install the target's zlib development package |
| Cross-compilation fails | Use a compiler and system libraries for the target, not the host |

`js`, `wasip1`, TinyGo, and go-fuzz builds use the unavailable-backend implementation.

## Versions and updates

Core and confidential have independent versions. Each confidential release specifies a minimum core version. Go adds core if it is missing, upgrades it if it is too old, and keeps a newer version if you already use one. Updating core does not automatically update confidential.

Minor releases of a `v0` module can include breaking changes. Review the [core changelog](https://github.com/XRPLF/xrpl-go/blob/main/CHANGELOG.md) and [confidential changelog](https://github.com/XRPLF/xrpl-go/blob/main/confidential/CHANGELOG.md) before upgrading. Run the command for the module you want to update.

```bash
go get github.com/XRPLF/xrpl-go@latest
go get github.com/XRPLF/xrpl-go/confidential@latest
```

To select a specific confidential release, use the version from its Git tag without the `confidential/` prefix. For a tag of the form `confidential/vX.Y.Z`, use `@vX.Y.Z`.

## Development workspace

For a local checkout, use the [contributor guide](https://github.com/XRPLF/xrpl-go/blob/main/CONTRIBUTING.md#work-on-confidential-helpers). It covers `make workspace`, local dependency selection, tests, and examples. Published-module users do not need a workspace or a local `replace` directive.
