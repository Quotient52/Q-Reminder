package updater

import (
	"strconv"
	"strings"
)

// CompareVersions compares two semantic versions. It returns -1 if a < b,
// 0 if they are equal, and 1 if a > b. A leading "v", build metadata and
// pre-release suffixes are handled; pre-releases sort below final releases.
func CompareVersions(a, b string) int {
	coreA, preA := parseVersion(a)
	coreB, preB := parseVersion(b)

	n := len(coreA)
	if len(coreB) > n {
		n = len(coreB)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(coreA) {
			x = coreA[i]
		}
		if i < len(coreB) {
			y = coreB[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}

	switch {
	case preA == "" && preB == "":
		return 0
	case preA == "":
		return 1
	case preB == "":
		return -1
	}
	return comparePrerelease(preA, preB)
}

func parseVersion(v string) ([]int, string) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	pre := ""
	if i := strings.IndexByte(v, '-'); i >= 0 {
		pre = v[i+1:]
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	core := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			core = append(core, 0)
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			break
		}
		core = append(core, n)
	}
	return core, pre
}

func comparePrerelease(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		if i >= len(as) {
			return -1
		}
		if i >= len(bs) {
			return 1
		}
		x, y := as[i], bs[i]
		xn, xerr := strconv.Atoi(x)
		yn, yerr := strconv.Atoi(y)
		switch {
		case xerr == nil && yerr == nil:
			if xn != yn {
				if xn < yn {
					return -1
				}
				return 1
			}
		case xerr == nil:
			return -1 // numeric identifiers have lower precedence
		case yerr == nil:
			return 1
		default:
			if x != y {
				if x < y {
					return -1
				}
				return 1
			}
		}
	}
	return 0
}
