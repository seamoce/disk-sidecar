//go:build cgo

package scan

// #include <pthread/qos.h>
import "C"

// A check shares its write lock with interactive marks. macOS can throttle
// background I/O for longer than the transaction itself. Utility is still
// below normal UI work, but lets the check commit and yield the lock promptly.
func init() {
	checkPriority = func() {
		if C.pthread_set_qos_class_self_np(C.QOS_CLASS_UTILITY, 0) != 0 {
			background()
		}
	}
}
