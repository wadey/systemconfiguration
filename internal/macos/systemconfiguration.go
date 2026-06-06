// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

package macos

import (
	"runtime"
	"unsafe"
)

const (
	kSCNetworkReachabilityFlagsTransientConnection  uint32 = 1 << 0
	kSCNetworkReachabilityFlagsReachable            uint32 = 1 << 1
	kSCNetworkReachabilityFlagsConnectionRequired   uint32 = 1 << 2
	kSCNetworkReachabilityFlagsConnectionOnTraffic  uint32 = 1 << 3
	kSCNetworkReachabilityFlagsInterventionRequired uint32 = 1 << 4
	kSCNetworkReachabilityFlagsConnectionOnDemand   uint32 = 1 << 5
	kSCNetworkReachabilityFlagsIsLocalAddress       uint32 = 1 << 6
	kSCNetworkReachabilityFlagsIsDirect             uint32 = 1 << 7
	kSCNetworkReachabilityFlagsIsBSDSystemRoute     uint32 = 1 << 8
)

//go:cgo_import_dynamic sc_SCDynamicStoreCopyProxies SCDynamicStoreCopyProxies "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreCopyProxies(allocator CFRef) CFRef {
	ret := syscall(funcPC(sc_SCDynamicStoreCopyProxies_trampoline), uintptr(allocator), 0, 0, 0, 0, 0)
	return CFRef(ret)
}
func sc_SCDynamicStoreCopyProxies_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreCreate SCDynamicStoreCreate "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreCreate(allocator CFRef, name string, callout uintptr, context uintptr) CFRef {
	var nameCF CFString
	if name != "" {
		nameCF = StringToCFString(name)
		defer CFRelease(CFRef(nameCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreCreate_trampoline), uintptr(allocator), uintptr(nameCF), callout, context, 0, 0)
	return CFRef(ret)
}
func sc_SCDynamicStoreCreate_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreCopyValue SCDynamicStoreCopyValue "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreCopyValue(store CFRef, key string) CFRef {
	var keyCF CFString
	if key != "" {
		keyCF = StringToCFString(key)
		defer CFRelease(CFRef(keyCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreCopyValue_trampoline), uintptr(store), uintptr(keyCF), 0, 0, 0, 0)
	return CFRef(ret)
}
func sc_SCDynamicStoreCopyValue_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreCopyKeyList SCDynamicStoreCopyKeyList "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreCopyKeyList(store CFRef, pattern string) CFRef {
	var patternCF CFString
	if pattern != "" {
		patternCF = StringToCFString(pattern)
		defer CFRelease(CFRef(patternCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreCopyKeyList_trampoline), uintptr(store), uintptr(patternCF), 0, 0, 0, 0)
	return CFRef(ret)
}
func sc_SCDynamicStoreCopyKeyList_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreSetValue SCDynamicStoreSetValue "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreSetValue(store CFRef, key string, value CFRef) bool {
	var keyCF CFString
	if key != "" {
		keyCF = StringToCFString(key)
		defer CFRelease(CFRef(keyCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreSetValue_trampoline), uintptr(store), uintptr(keyCF), uintptr(value), 0, 0, 0)
	return ret != 0
}
func sc_SCDynamicStoreSetValue_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreAddValue SCDynamicStoreAddValue "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreAddValue(store CFRef, key string, value CFRef) bool {
	var keyCF CFString
	if key != "" {
		keyCF = StringToCFString(key)
		defer CFRelease(CFRef(keyCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreAddValue_trampoline), uintptr(store), uintptr(keyCF), uintptr(value), 0, 0, 0)
	return ret != 0
}
func sc_SCDynamicStoreAddValue_trampoline()

//go:cgo_import_dynamic sc_SCDynamicStoreRemoveValue SCDynamicStoreRemoveValue "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCDynamicStoreRemoveValue(store CFRef, key string) bool {
	var keyCF CFString
	if key != "" {
		keyCF = StringToCFString(key)
		defer CFRelease(CFRef(keyCF))
	}
	ret := syscall(funcPC(sc_SCDynamicStoreRemoveValue_trampoline), uintptr(store), uintptr(keyCF), 0, 0, 0, 0)
	return ret != 0
}
func sc_SCDynamicStoreRemoveValue_trampoline()

//go:cgo_import_dynamic sc_SCNetworkReachabilityCreateWithAddress SCNetworkReachabilityCreateWithAddress "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCNetworkReachabilityCreateWithAddress(allocator CFRef, address uintptr) CFRef {
	ret := syscall(funcPC(sc_SCNetworkReachabilityCreateWithAddress_trampoline), uintptr(allocator), address, 0, 0, 0, 0)
	return CFRef(ret)
}
func sc_SCNetworkReachabilityCreateWithAddress_trampoline()

//go:cgo_import_dynamic sc_SCNetworkReachabilityCreateWithName SCNetworkReachabilityCreateWithName "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCNetworkReachabilityCreateWithName(allocator CFRef, nodename string) CFRef {
	var nodenamePtr uintptr
	var nodenameBytes []byte
	if nodename != "" {
		nodenameBytes = append([]byte(nodename), 0)
		nodenamePtr = uintptr(unsafe.Pointer(unsafe.SliceData(nodenameBytes)))
	}
	ret := syscall(funcPC(sc_SCNetworkReachabilityCreateWithName_trampoline), uintptr(allocator), nodenamePtr, 0, 0, 0, 0)
	runtime.KeepAlive(nodenameBytes)
	return CFRef(ret)
}
func sc_SCNetworkReachabilityCreateWithName_trampoline()

//go:cgo_import_dynamic sc_SCNetworkReachabilityGetFlags SCNetworkReachabilityGetFlags "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"

func SCNetworkReachabilityGetFlags(target CFRef, flags *uint32) bool {
	ret := syscall(funcPC(sc_SCNetworkReachabilityGetFlags_trampoline), uintptr(target), uintptr(unsafe.Pointer(flags)), 0, 0, 0, 0)
	return ret != 0
}
func sc_SCNetworkReachabilityGetFlags_trampoline()
