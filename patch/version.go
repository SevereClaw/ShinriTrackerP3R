package patch

import "fmt"

// Newer reports whether the release tag, such as v1.2.3, is newer than the version, such as 1.2.0.
func Newer(tag, version string) bool {
	var next, current [3]int
	if n, _ := fmt.Sscanf(tag, "v%d.%d.%d", &next[0], &next[1], &next[2]); n != 3 {
		return false
	}
	fmt.Sscanf(version, "%d.%d.%d", &current[0], &current[1], &current[2])
	for i := range next {
		if next[i] != current[i] {
			return next[i] > current[i]
		}
	}
	return false
}
