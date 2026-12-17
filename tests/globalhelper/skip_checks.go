package globalhelper

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// SkipIfClusterNotConfiguredForExclusiveCPUs skips the current spec when the
// cluster cannot provide an exclusive or isolated CPU pool.
//
// Without a PerformanceProfile the CPU Manager policy is 'none', so a pod that
// requests exclusive CPUs (runtime class plus cpu-load-balancing annotations)
// is scheduled but never becomes Ready. The spec then fails on a readiness
// timeout instead of skipping, which is a false negative for the environment
// rather than a regression.
func SkipIfClusterNotConfiguredForExclusiveCPUs() {
	By("Check if running on Kind cluster")

	if IsKindCluster() {
		Skip("Exclusive CPU pool tests are not supported on Kind cluster")
	}

	By("Verify cluster is configured for exclusive CPU pools")

	configured, reason, err := IsClusterConfiguredForExclusiveCPUs()
	Expect(err).ToNot(HaveOccurred())

	if !configured {
		Skip("Cluster not configured for exclusive CPU pools: " + reason)
	}
}
