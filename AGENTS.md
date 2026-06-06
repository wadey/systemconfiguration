# Agent Rules for `systemconfig` Repository

This repository implements a **cgo-free** Go interface to macOS/Darwin system frameworks (`CoreFoundation` and `SystemConfiguration.framework`). It achieves this using Go's internal linker directives (`//go:cgo_import_dynamic`) and assembly trampolines to directly invoke macOS system symbols.

Follow these rules and steps when modifying or extending this codebase.

---

## 1. Core Architecture Constraints
* **No `import "C"` in `internal/macos`**: Go compiler restrictions forbid mixing Go files that import `"C"` (cgo) and native Go assembly (`.s`) files in the same package. The package must compile without any cgo files.
* **No `internal/abi` imports**: The standard library `internal/abi` package cannot be imported from outside GOROOT. Always use the custom `funcPC` helper function implemented in `corefoundation.go` to get the program counter of trampolines.
* **Dynamic Linking is Automatic**: The Go linker resolves dynamic symbols using the third argument (path to library) of the `//go:cgo_import_dynamic` directive and embeds Mach-O load commands. No external framework linker flags are needed.

---

## 2. Steps to Add a New Framework Function

### Step 1: Find the C Signature
Locate the macOS SDK C signature for the function you want to add.
Example:
```c
CFArrayRef SCDynamicStoreCopyKeyList (SCDynamicStoreRef store, CFStringRef pattern);
```

### Step 2: Declare the Dynamic Import
Add a `//go:cgo_import_dynamic` directive to `systemconfiguration.go` (or `corefoundation.go` for CoreFoundation symbols). Use the `sc_` prefix for the local import name to keep imports clean:
```go
//go:cgo_import_dynamic sc_SCDynamicStoreCopyKeyList SCDynamicStoreCopyKeyList "/System/Library/Frameworks/SystemConfiguration.framework/Versions/A/SystemConfiguration"
```

### Step 3: Implement the Go Wrapper
Define the Go wrapper function using the `syscall` function.
* **Type Conversion Rules**:
  * **CFStringRef**: Convert Go `string` using `StringToCFString` and ensure you call `defer CFRelease(CFRef(cfStr))` to avoid leaking memory.
  * **C String (`const char *`)**: Convert Go `string` to a null-terminated byte slice and get its pointer using `unsafe.Pointer(unsafe.SliceData(bytes))`. Call `runtime.KeepAlive(bytes)` after the syscall to prevent early garbage collection.
  * **CFRef**: All opaque CoreFoundation references map to the Go custom `CFRef` (`uintptr`) type.

Example implementation:
```go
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
```

### Step 4: Implement the Assembly Trampoline
Open `systemconfiguration.s` (or `corefoundation.s`) and define the trampoline that jumps to the dynamically imported symbol:
```assembly
TEXT ·sc_SCDynamicStoreCopyKeyList_trampoline(SB),NOSPLIT,$0-0
	JMP sc_SCDynamicStoreCopyKeyList(SB)
```

### Step 5: Write a Unit Test
Update or add a unit test in `systemconfiguration_test.go` to test execution. Ensure all resources returned from creation/copy methods are cleaned up with `CFRelease`:
```go
keys := SCDynamicStoreCopyKeyList(store, "Setup:/Network/Global/.*")
if keys != 0 {
	// do something...
	CFRelease(keys)
}
```
Run `go test -v ./...` to verify that the compilation and execution succeed.
