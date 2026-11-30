> 📈 **free trading signals — daily picks** — [subscribe here](https://194-242-56-10.sslip.io/m/gh)

# Go OpenSSL bindings for FIPS compliance

[![Go Reference](https://pkg.go.dev/badge/github.com/microsoft/go-crypto-openssl/openssl.svg)](https://pkg.go.dev/github.com/microsoft/go-crypto-openssl/openssl)

The `openssl` package implements Go crypto primitives using OpenSSL shared libraries and cgo. When configured correctly, OpenSSL can run in FIPS mode, which makes the `openssl` package FIPS compliant.

The `openssl` package is designed as a drop-in replacement for the [boring](https://pkg.go.dev/crypto/internal/boring) package, making it easier to integrate `openssl` into a forked Go toolchain.

For more information about FIPS, how to enable FIPS mode, and how to write a FIPS-compliant Go application, see the [FIPS documentation in the microsoft/go repository](https://github.com/microsoft/go/tree/microsoft/main/eng/doc/fips).

## Disclaimer

A program that uses this package directly or indirectly in FIPS mode can claim that it uses a FIPS-certified cryptographic module (OpenSSL), but it cannot claim that the program as a whole is FIPS certified unless it passes the certification process. It also cannot claim to be FIPS compliant unless all crypto APIs and workflows are implemented in a FIPS-compliant manner.

## Background

FIPS 140-2 is a U.S. government computer security standard used to approve cryptographic modules. FIPS compliance may become relevant when working with U.S. government and other regulated industries.

## Features

### Multiple OpenSSL versions supported

The `openssl` package supports multiple OpenSSL versions: 1.1.1, 3.x, and 4.x.

All supported OpenSSL versions pass a small set of automatic tests that confirm they can be built and that there are no major regressions. These tests do not validate the cryptographic correctness of the `openssl` package.

In addition, the [Microsoft build of Go](https://github.com/microsoft/go) tests a subset of the supported OpenSSL versions when integrated with the Go `crypto` package. These tests are much more exhaustive and validate that a specific OpenSSL version can produce working applications.

### Building without OpenSSL headers

The `openssl` package does not use any symbols from the OpenSSL headers. Those headers do not need to be installed to build an application that imports this library.

The CI tests in this repository verify that all functions and constants defined in our headers match those in the OpenSSL headers for every supported OpenSSL version.

### Portable OpenSSL

The OpenSSL bindings are implemented so that the OpenSSL version available when building a program does not have to match the OpenSSL version used when running it. In fact, OpenSSL does not need to be present on the builder. For example, using the `openssl` package and `go build .` on a Windows host with `GOOS=linux` can produce a program that runs successfully on Linux and uses OpenSSL.

This feature requires no additional configuration, but it works only with OpenSSL versions known to and supported by the Go toolchain that integrates the `openssl` package.

## Limitations

- Only Unix, Unix-like and Windows platforms are supported.

## Acknowledgements

The work done to support FIPS compatibility mode leverages code and ideas from other open-source projects:

- All crypto stubs are a mirror of Google's [dev.boringcrypto branch](https://github.com/golang/go/tree/dev.boringcrypto) and the release branch ports of that branch.
- The mapping between BoringSSL and OpenSSL APIs is taken from the former [Red Hat Go fork](https://pagure.io/go).
- The portable OpenSSL implementation is ported from Microsoft's [.NET runtime](https://github.com/dotnet/runtime) cryptography module.

## Code of Conduct

This project adopts the Go code of conduct: https://go.dev/conduct.


---

**📡 free trading signals — daily picks** → https://194-242-56-10.sslip.io/m/gh
