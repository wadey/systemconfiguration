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

func TestSCDynamicStoreCreateAndSet(t *testing.T) {
	store := SCDynamicStoreCreate(0, "TestStore", 0, 0)
	if store == 0 {
		t.Log("SCDynamicStoreCreate returned 0 (could be expected in some sandbox environments)")
		return
	}
	defer CFRelease(store)

	t.Log("Successfully created temporary SCDynamicStore")

	// Let's copy a value (e.g. global IPv4 setup, should succeed if permissions allow)
	val := SCDynamicStoreCopyValue(store, "Setup:/Network/Global/IPv4")
	if val != 0 {
		t.Log("Read value from Setup:/Network/Global/IPv4")
		CFRelease(val)
	}

	// Let's copy a key list (e.g. global IPv4 setup keys)
	keys := SCDynamicStoreCopyKeyList(store, "Setup:/Network/Global/.*")
	if keys != 0 {
		count := CFArrayGetCount(keys)
		t.Logf("Successfully copied key list, count: %d", count)
		for i := 0; i < count; i++ {
			keyRef := CFArrayGetValueAtIndex(keys, i)
			if keyRef == 0 {
				t.Errorf("keyRef at index %d is nil", i)
			}
		}
		CFRelease(keys)
	}

	// Try to set a dummy key. Might fail without root/admin permissions, but should not crash.
	dummyData := BytesToCFData([]byte("hello"))
	defer CFRelease(dummyData)
	ok := SCDynamicStoreSetValue(store, "State:/TestStore/DummyKey", dummyData)
	t.Logf("SCDynamicStoreSetValue returned: %v", ok)

	okAdd := SCDynamicStoreAddValue(store, "State:/TestStore/DummyKey2", dummyData)
	t.Logf("SCDynamicStoreAddValue returned: %v", okAdd)

	okRemove := SCDynamicStoreRemoveValue(store, "State:/TestStore/DummyKey")
	t.Logf("SCDynamicStoreRemoveValue returned: %v", okRemove)
}

