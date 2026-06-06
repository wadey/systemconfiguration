// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package systemconfig

import (
	"errors"
	"github.com/wadey/systemconfig/internal/macos"
)

// ProxySettings represents the system-wide HTTP and HTTPS proxy settings.
type ProxySettings struct {
	HTTPEnable  bool
	HTTPProxy   string
	HTTPPort    int
	HTTPSEnable bool
	HTTPSProxy  string
	HTTPSPort   int
}

// GetProxySettings retrieves the current system-wide proxy settings.
func GetProxySettings() (*ProxySettings, error) {
	proxiesRef := macos.SCDynamicStoreCopyProxies(0)
	if proxiesRef == 0 {
		return nil, errors.New("failed to retrieve proxy settings")
	}
	defer macos.CFRelease(proxiesRef)

	readBool := func(keyName string) bool {
		cfKey := macos.StringToCFString(keyName)
		defer macos.CFRelease(macos.CFRef(cfKey))
		valRef, ok := macos.CFDictionaryGetValueIfPresent(proxiesRef, cfKey)
		if !ok || valRef == 0 {
			return false
		}
		num, err := macos.CFNumberGetValue(valRef)
		if err != nil {
			return false
		}
		return num != 0
	}

	readString := func(keyName string) string {
		cfKey := macos.StringToCFString(keyName)
		defer macos.CFRelease(macos.CFRef(cfKey))
		valRef, ok := macos.CFDictionaryGetValueIfPresent(proxiesRef, cfKey)
		if !ok || valRef == 0 {
			return ""
		}
		return macos.CFStringToString(valRef)
	}

	readInt := func(keyName string) int {
		cfKey := macos.StringToCFString(keyName)
		defer macos.CFRelease(macos.CFRef(cfKey))
		valRef, ok := macos.CFDictionaryGetValueIfPresent(proxiesRef, cfKey)
		if !ok || valRef == 0 {
			return 0
		}
		num, err := macos.CFNumberGetValue(valRef)
		if err != nil {
			return 0
		}
		return int(num)
	}

	return &ProxySettings{
		HTTPEnable:  readBool("HTTPEnable"),
		HTTPProxy:   readString("HTTPProxy"),
		HTTPPort:    readInt("HTTPPort"),
		HTTPSEnable: readBool("HTTPSEnable"),
		HTTPSProxy:  readString("HTTPSProxy"),
		HTTPSPort:   readInt("HTTPSPort"),
	}, nil
}

// ReachabilityFlags represents plain Go flags indicating network reachability.
type ReachabilityFlags struct {
	TransientConnection  bool
	Reachable            bool
	ConnectionRequired   bool
	ConnectionOnTraffic  bool
	InterventionRequired bool
	ConnectionOnDemand   bool
	IsLocalAddress       bool
	IsDirect             bool
}

// Reachability wraps SCNetworkReachability to monitor network address reachability.
type Reachability struct {
	ref macos.CFRef
}

// NewReachability creates a reachability query for the given host.
func NewReachability(host string) (*Reachability, error) {
	ref := macos.SCNetworkReachabilityCreateWithName(0, host)
	if ref == 0 {
		return nil, errors.New("failed to create SCNetworkReachability reference")
	}
	return &Reachability{ref: ref}, nil
}

// Close closes the reachability reference.
func (r *Reachability) Close() {
	if r.ref != 0 {
		macos.CFRelease(r.ref)
		r.ref = 0
	}
}

// GetFlags retrieves the current reachability flags for the target host.
func (r *Reachability) GetFlags() (ReachabilityFlags, error) {
	var rawFlags uint32
	if !macos.SCNetworkReachabilityGetFlags(r.ref, &rawFlags) {
		return ReachabilityFlags{}, errors.New("failed to retrieve SCNetworkReachability flags")
	}

	const (
		kSCNetworkReachabilityFlagsTransientConnection uint32 = 1 << 0
		kSCNetworkReachabilityFlagsReachable            uint32 = 1 << 1
		kSCNetworkReachabilityFlagsConnectionRequired   uint32 = 1 << 2
		kSCNetworkReachabilityFlagsConnectionOnTraffic  uint32 = 1 << 3
		kSCNetworkReachabilityFlagsInterventionRequired uint32 = 1 << 4
		kSCNetworkReachabilityFlagsConnectionOnDemand   uint32 = 1 << 5
		kSCNetworkReachabilityFlagsIsLocalAddress       uint32 = 1 << 6
		kSCNetworkReachabilityFlagsIsDirect            uint32 = 1 << 7
	)

	return ReachabilityFlags{
		TransientConnection:  (rawFlags & kSCNetworkReachabilityFlagsTransientConnection) != 0,
		Reachable:            (rawFlags & kSCNetworkReachabilityFlagsReachable) != 0,
		ConnectionRequired:   (rawFlags & kSCNetworkReachabilityFlagsConnectionRequired) != 0,
		ConnectionOnTraffic:  (rawFlags & kSCNetworkReachabilityFlagsConnectionOnTraffic) != 0,
		InterventionRequired: (rawFlags & kSCNetworkReachabilityFlagsInterventionRequired) != 0,
		ConnectionOnDemand:   (rawFlags & kSCNetworkReachabilityFlagsConnectionOnDemand) != 0,
		IsLocalAddress:       (rawFlags & kSCNetworkReachabilityFlagsIsLocalAddress) != 0,
		IsDirect:             (rawFlags & kSCNetworkReachabilityFlagsIsDirect) != 0,
	}, nil
}

// DynamicStore wraps a dynamic store session to the macOS System Configuration registry.
type DynamicStore struct {
	ref macos.CFRef
}

// NewDynamicStore establishes a dynamic store session with the given client name.
func NewDynamicStore(name string) (*DynamicStore, error) {
	ref := macos.SCDynamicStoreCreate(0, name, 0, 0)
	if ref == 0 {
		return nil, errors.New("failed to create SCDynamicStore session")
	}
	return &DynamicStore{ref: ref}, nil
}

// Close closes the dynamic store session.
func (d *DynamicStore) Close() {
	if d.ref != 0 {
		macos.CFRelease(d.ref)
		d.ref = 0
	}
}

// CopyKeyList returns a list of keys currently set in the store matching the pattern.
func (d *DynamicStore) CopyKeyList(pattern string) ([]string, error) {
	keysRef := macos.SCDynamicStoreCopyKeyList(d.ref, pattern)
	if keysRef == 0 {
		return nil, nil
	}
	defer macos.CFRelease(keysRef)

	count := macos.CFArrayGetCount(keysRef)
	keys := make([]string, count)
	for i := 0; i < count; i++ {
		keyCF := macos.CFArrayGetValueAtIndex(keysRef, i)
		keys[i] = macos.CFStringToString(keyCF)
	}
	return keys, nil
}

// GetStringValue retrieves the string value of a key in the dynamic store.
func (d *DynamicStore) GetStringValue(key string) (string, error) {
	valRef := macos.SCDynamicStoreCopyValue(d.ref, key)
	if valRef == 0 {
		return "", nil
	}
	defer macos.CFRelease(valRef)
	return macos.CFStringToString(valRef), nil
}

// SetStringValue sets a string value of a key in the dynamic store.
func (d *DynamicStore) SetStringValue(key string, val string) error {
	cfStr := macos.StringToCFString(val)
	valRef := macos.CFRef(cfStr)
	defer macos.CFRelease(valRef)

	if !macos.SCDynamicStoreSetValue(d.ref, key, valRef) {
		return errors.New("failed to set dynamic store value")
	}
	return nil
}

// AddStringValue adds a new string value of a key in the dynamic store.
func (d *DynamicStore) AddStringValue(key string, val string) error {
	cfStr := macos.StringToCFString(val)
	valRef := macos.CFRef(cfStr)
	defer macos.CFRelease(valRef)

	if !macos.SCDynamicStoreAddValue(d.ref, key, valRef) {
		return errors.New("failed to add dynamic store value")
	}
	return nil
}

// RemoveValue deletes a key and its value from the dynamic store.
func (d *DynamicStore) RemoveValue(key string) error {
	if !macos.SCDynamicStoreRemoveValue(d.ref, key) {
		return errors.New("failed to remove dynamic store value")
	}
	return nil
}
