// free signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

//go:build !asan

package openssl_test

func Asan() bool {
	return false
}
