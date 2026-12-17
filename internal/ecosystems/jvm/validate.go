package jvm

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// reserved holds Java keywords and literals, plus Kotlin hard keywords, none
// of which can name a package segment without escaping in at least one
// supported language.
var reserved = func() map[string]bool {
	words := strings.Fields(`
		abstract assert boolean break byte case catch char class const continue
		default do double else enum extends final finally float for goto if
		implements import instanceof int interface long native new package
		private protected public return short static strictfp super switch
		synchronized this throw throws transient try void volatile while
		true false null _
		as fun in is object typealias typeof val var when`)
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}()

var (
	identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	coordinate = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)*$`)
	version    = regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`)

	invalidCoordinateRun = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)
)

// ValidatePackage reports whether s is a package name usable from both Java
// and Kotlin: dot-separated ASCII identifiers, none of them a keyword. "$"
// is legal in Java but not in Kotlin, so it is refused.
func ValidatePackage(s string) error {
	if s == "" {
		return errors.New("must not be empty")
	}
	for seg := range strings.SplitSeq(s, ".") {
		switch {
		case seg == "":
			return fmt.Errorf("%q has an empty segment", s)
		case reserved[seg]:
			return fmt.Errorf("%q: segment %q is a reserved keyword", s, seg)
		case !identifier.MatchString(seg):
			return fmt.Errorf("%q: segment %q is not a valid identifier (ASCII letters, digits and _, not starting with a digit)", s, seg)
		}
	}
	return nil
}

// ValidateCoordinate reports whether s is a valid Maven group or artifact
// ID: dot-separated runs of ASCII letters, digits, "_" and "-".
func ValidateCoordinate(s string) error {
	if !coordinate.MatchString(s) {
		return fmt.Errorf("%q is not a valid Maven coordinate (ASCII letters, digits, ., _ and -)", s)
	}
	return nil
}

// ValidateVersion reports whether s is a usable project version.
func ValidateVersion(s string) error {
	if !version.MatchString(s) {
		return fmt.Errorf("%q is not a valid version (ASCII letters, digits, ., _, + and -)", s)
	}
	return nil
}

// DeriveArtifact builds an artifact ID from a project name. A name that is
// already a valid coordinate is kept as it is. Otherwise each run of other
// characters becomes "-", empty "."-separated segments are dropped, and "-"
// is trimmed from each segment's ends. When nothing usable is left the name
// is returned unchanged, so validation reports it.
func DeriveArtifact(name string) string {
	if ValidateCoordinate(name) == nil {
		return name
	}
	var segs []string
	for seg := range strings.SplitSeq(invalidCoordinateRun.ReplaceAllString(name, "-"), ".") {
		if seg = strings.Trim(seg, "-"); seg != "" {
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return name
	}
	return strings.Join(segs, ".")
}

// DerivePackage builds a package name from a group and an artifact ID.
//
// Rule: split both on "."; in each segment keep only ASCII letters, digits
// and "_", lowercased; drop segments that end up empty; prefix "_" to a
// segment starting with a digit; suffix "_" to a reserved keyword. The
// result always passes ValidatePackage unless both inputs are empty.
func DerivePackage(group, artifact string) string {
	var segs []string
	for seg := range strings.SplitSeq(group+"."+artifact, ".") {
		var b strings.Builder
		for _, r := range strings.ToLower(seg) {
			if r == '_' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			}
		}
		s := b.String()
		switch {
		case s == "":
			continue
		case s[0] >= '0' && s[0] <= '9':
			s = "_" + s
		case reserved[s]:
			s += "_"
		}
		segs = append(segs, s)
	}
	return strings.Join(segs, ".")
}

// ClassName turns free text into a PascalCase Java and Kotlin class name:
// words split on anything but ASCII letters and digits, each capitalized,
// with "App" prefixed when the result would be empty or start with a digit.
// Capitalized names never collide with keywords.
func ClassName(s string) string {
	var b strings.Builder
	upper := true
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			if upper {
				r -= 'a' - 'A'
			}
			b.WriteRune(r)
			upper = false
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
			upper = false
		default:
			upper = true
		}
	}
	name := b.String()
	if name == "" || (name[0] >= '0' && name[0] <= '9') {
		name = "App" + name
	}
	return name
}
