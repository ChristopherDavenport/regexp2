package regexp2

import "testing"

// Case-insensitive classes over large ranges must keep their meaning now that
// adding case equivalences visits only the runes that fold.
func TestIgnoreCaseLargeClasses(t *testing.T) {
	for _, c := range []struct {
		pattern string
		opts    RegexOptions
		in      string
		want    bool
	}{
		{`^[^@]$`, IgnoreCase, "A", true},
		{`^[^@]$`, IgnoreCase, "@", false},
		{`^[^a]$`, IgnoreCase, "A", false},
		{`^[^a-z]$`, IgnoreCase, "Q", false},
		{`^[a-z]$`, IgnoreCase, "K", true},
		{`^[a-z]$`, IgnoreCase, "K", true},               // KELVIN SIGN folds to k
		{`^[a-z]$`, IgnoreCase | ECMAScript, "K", false}, // legacy /i: non-ASCII never maps to ASCII
		{`^[a-z]$`, IgnoreCase | ECMAScript | Unicode, "K", true},
		{`^[Ѐ-ӿ]+$`, IgnoreCase, "ЖЖж", true},
		{`^.+AppleWebKit(?!.*Safari)`, IgnoreCase, "Mozilla/5.0 applewebkit/537", true},
		{`^\S+$`, IgnoreCase, "Σσς", true},
	} {
		re := MustCompile(c.pattern, c.opts)
		if got, err := re.MatchString(c.in); err != nil || got != c.want {
			t.Errorf("%q (opts %d) on %q = %v, %v; want %v", c.pattern, c.opts, c.in, got, err, c.want)
		}
	}
}

// BenchmarkCompileIgnoreCaseNegatedClass: compiling an IgnoreCase pattern with
// a negated class visited every rune of the class's ranges (~1.1M) looking for
// case equivalences: 10-40ms per compile. GitHub's router compiles patterns
// like this hundreds of times per page.
func BenchmarkCompileIgnoreCaseNegatedClass(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := Compile(`^/blob/([^\/]+)(?:\/(.+)|\/*)$`, IgnoreCase|ECMAScript); err != nil {
			b.Fatal(err)
		}
	}
}
