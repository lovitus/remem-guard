//go:build darwin && cgo

package guard

/*
#include <stdint.h>
#include <libproc.h>
#include <sys/resource.h>

static uint64_t remem_proc_pid_phys_footprint(int pid) {
	rusage_info_current info;
	int rc = proc_pid_rusage(pid, RUSAGE_INFO_CURRENT, (rusage_info_t *)&info);
	if (rc != 0) {
		return 0;
	}
	return (uint64_t)info.ri_phys_footprint;
}
*/
import "C"

func processFootprintBytes(pid int32) uint64 {
	if pid <= 0 {
		return 0
	}
	return uint64(C.remem_proc_pid_phys_footprint(C.int(pid)))
}
