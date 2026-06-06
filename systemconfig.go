// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package systemconfig

import (
	"errors"
	"github.com/wadey/systemconfig/internal/macos"
)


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
