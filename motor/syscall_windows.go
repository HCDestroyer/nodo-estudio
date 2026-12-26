package motor

import "syscall"

//go:uintptrescapes
func syscallN(a uintptr, args ...uintptr) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(a, args...)
}
