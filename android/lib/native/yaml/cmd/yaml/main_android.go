package main

import "C"
import (
	"unsafe"

	"yumebox/profileyaml"
)

// The input is borrowed only for this call. The caller frees the returned C string.
//
//export profile_yaml_convert
func profile_yaml_convert(data *C.char, length C.size_t, marshal C.int, failed *C.int) *C.char {
	convert := profileyaml.Parse
	if marshal != 0 {
		convert = profileyaml.Marshal
	}
	result, err := convert(unsafe.Slice((*byte)(unsafe.Pointer(data)), int(length)))
	if err != nil {
		*failed = 1
		return C.CString(err.Error())
	}
	return C.CString(string(result))
}

func main() {}
