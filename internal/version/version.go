// Package version is the version of the app, as releases are tagged: v0.1.0 is Version
// "0.1.0". scripts/set-version.sh changes it here and in the build files, which a test keeps
// in step, and the release workflow builds only a tag that matches it.
package version

import (
	"strconv"
	"strings"
)

// Version is the app's semantic version, without the v.
const Version = "0.4.0"

// Newer says whether version a is newer than b, comparing their numbers one by one, such as
// 1.10.0 after 1.9.2. One without a version is not newer.
func Newer(a, b string) bool {
	if a == "" {
		return false
	}
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(pa), len(pb)) {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}
