//go:build darwin && !cgo

package guard

func processFootprintBytes(pid int32) uint64 {
	return 0
}
