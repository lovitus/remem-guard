//go:build !darwin

package guard

func processFootprintBytes(pid int32) uint64 {
	return 0
}
