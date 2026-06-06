// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin

#include "textflag.h"

// The trampolines are ABIInternal as they are address-taken in
// Go code.

TEXT ·sc_CFDataCreate_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFDataCreate(SB)

TEXT ·sc_CFStringCreateWithBytes_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFStringCreateWithBytes(SB)

TEXT ·sc_CFArrayGetCount_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFArrayGetCount(SB)

TEXT ·sc_CFArrayGetValueAtIndex_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFArrayGetValueAtIndex(SB)

TEXT ·sc_CFRelease_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFRelease(SB)

TEXT ·sc_CFStringCreateExternalRepresentation_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFStringCreateExternalRepresentation(SB)

TEXT ·sc_CFDataGetLength_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFDataGetLength(SB)

TEXT ·sc_CFDataGetBytePtr_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFDataGetBytePtr(SB)

TEXT ·sc_CFDictionaryGetValueIfPresent_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFDictionaryGetValueIfPresent(SB)

TEXT ·sc_CFNumberGetValue_trampoline(SB),NOSPLIT,$0-0
	JMP	sc_CFNumberGetValue(SB)
