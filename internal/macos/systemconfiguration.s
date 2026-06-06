// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

#include "textflag.h"

// The trampolines are ABIInternal as they are address-taken in
// Go code.

TEXT ·sc_SCDynamicStoreCopyProxies_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreCopyProxies(SB)

TEXT ·sc_SCDynamicStoreCreate_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreCreate(SB)

TEXT ·sc_SCDynamicStoreCopyValue_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreCopyValue(SB)

TEXT ·sc_SCDynamicStoreCopyKeyList_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreCopyKeyList(SB)

TEXT ·sc_SCDynamicStoreSetValue_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreSetValue(SB)

TEXT ·sc_SCDynamicStoreAddValue_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreAddValue(SB)

TEXT ·sc_SCDynamicStoreRemoveValue_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreRemoveValue(SB)

TEXT ·sc_SCNetworkReachabilityCreateWithAddress_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCNetworkReachabilityCreateWithAddress(SB)

TEXT ·sc_SCNetworkReachabilityCreateWithName_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCNetworkReachabilityCreateWithName(SB)

TEXT ·sc_SCNetworkReachabilityGetFlags_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCNetworkReachabilityGetFlags(SB)
