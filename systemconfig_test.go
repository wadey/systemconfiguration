// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package systemconfig

import (
	"testing"
)

func TestGetProxySettings(t *testing.T) {
	settings, err := GetProxySettings()
	if err != nil {
		t.Fatalf("GetProxySettings failed: %v", err)
	}
	t.Logf("HTTP Proxy: %q (enabled: %v, port: %d)", settings.HTTPProxy, settings.HTTPEnable, settings.HTTPPort)
	t.Logf("HTTPS Proxy: %q (enabled: %v, port: %d)", settings.HTTPSProxy, settings.HTTPSEnable, settings.HTTPSPort)
}

func TestReachability(t *testing.T) {
	r, err := NewReachability("localhost")
	if err != nil {
		t.Fatalf("NewReachability failed: %v", err)
	}
	defer r.Close()

	flags, err := r.GetFlags()
	if err != nil {
		t.Fatalf("GetFlags failed: %v", err)
	}
	t.Logf("Localhost flags: %+v", flags)
}

func TestDynamicStore(t *testing.T) {
	store, err := NewDynamicStore("TestApp")
	if err != nil {
		t.Fatalf("NewDynamicStore failed: %v", err)
	}
	defer store.Close()

	keys, err := store.CopyKeyList("Setup:/Network/Global/.*")
	if err != nil {
		t.Fatalf("CopyKeyList failed: %v", err)
	}
	t.Logf("Found global keys: %v", keys)

	// Test GetStringValue / SetStringValue / AddStringValue / RemoveValue (which might return false or error under sandbox, but should not crash)
	val, err := store.GetStringValue("State:/TestApp/DummyKey")
	if err != nil {
		t.Fatalf("GetStringValue failed: %v", err)
	}
	t.Logf("Initial value of dummy key: %q", val)

	err = store.SetStringValue("State:/TestApp/DummyKey", "hello")
	t.Logf("SetStringValue returned: %v", err)

	err = store.AddStringValue("State:/TestApp/DummyKey2", "world")
	t.Logf("AddStringValue returned: %v", err)

	err = store.RemoveValue("State:/TestApp/DummyKey")
	t.Logf("RemoveValue returned: %v", err)
}
