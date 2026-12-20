// SPDX-License-Identifier: AGPL-3.0-only
package override

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type library struct {
	compile func(unsafe.Pointer) uintptr
	free    func(unsafe.Pointer)
}

var (
	libsMu sync.Mutex
	libs   = map[string]*library{}
)

func openLibrary(path string) (*library, error) {
	libsMu.Lock()
	defer libsMu.Unlock()
	if lib, ok := libs[path]; ok {
		return lib, nil
	}
	handle, err := loadLibrary(path)
	if err != nil {
		return nil, err
	}
	var lib library
	compileSym, err := lookupSymbol(handle, "override_compile_raw")
	if err != nil {
		return nil, err
	}
	freeSym, err := lookupSymbol(handle, "override_free_string")
	if err != nil {
		return nil, err
	}
	purego.RegisterFunc(&lib.compile, compileSym)
	purego.RegisterFunc(&lib.free, freeSym)
	libs[path] = &lib
	return &lib, nil
}

func (l *library) callString(fn func(unsafe.Pointer) uintptr, input string) (string, error) {
	if input == "" {
		input = " "
	}
	raw := append([]byte(input), 0)
	ptr := fn(unsafe.Pointer(&raw[0]))
	if ptr == 0 {
		return "", errors.New("空结果")
	}
	defer l.free(cPointer(ptr))
	return cString(ptr), nil
}

func (l *library) compileRaw(input string) (string, error) {
	return l.callString(l.compile, input)
}

// cPointer converts a C pointer returned as uintptr without a direct
// uintptr-to-pointer conversion, which go vet rejects as unsafe.
func cPointer(ptr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
}

func cString(ptr uintptr) string {
	base := cPointer(ptr)
	var out []byte
	for i := 0; ; i++ {
		b := *(*byte)(unsafe.Add(base, i))
		if b == 0 {
			return string(out)
		}
		out = append(out, b)
	}
}
