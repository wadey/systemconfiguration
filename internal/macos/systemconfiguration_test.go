// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

package macos

import (
	"testing"
)

func TestSCDynamicStoreCopyProxies(t *testing.T) {
	// kCFAllocatorDefault is 0
	proxies := SCDynamicStoreCopyProxies(0)
	if proxies != 0 {
		t.Log("Successfully retrieved system proxies dictionary")
		CFRelease(proxies)
	} else {
		t.Log("No system proxies dictionary returned (possibly nil if none configured)")
	}
}

func TestSCNetworkReachability(t *testing.T) {
	ref := SCNetworkReachabilityCreateWithName(0, "localhost")
	if ref == 0 {
		t.Fatal("SCNetworkReachabilityCreateWithName returned 0")
	}
	defer CFRelease(ref)

	var flags uint32
	ok := SCNetworkReachabilityGetFlags(ref, &flags)
	if !ok {
		t.Fatal("SCNetworkReachabilityGetFlags failed")
	}

	t.Logf("Reachability flags for localhost: 0x%x", flags)
	if (flags & kSCNetworkReachabilityFlagsReachable) != 0 {
		t.Log("localhost is reachable")
	} else {
		t.Log("localhost is not reachable")
	}
}
