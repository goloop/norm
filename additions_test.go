package norm

import "testing"

func TestIP(t *testing.T) {
	// IPv6 is canonicalized (lowercase, compressed).
	v, ok := IP("2001:0DB8:0000:0000:0000:0000:0000:0001")
	check(t, "ipv6 canonical", v, ok, "2001:db8::1", true)

	v, ok = IP(" 192.168.000.001 ")
	// Leading zeros are not valid in netip; the scrubbed value is returned as-is.
	if ok {
		t.Logf("note: %q accepted as %q", "192.168.000.001", v)
	}

	v, ok = IP("192.168.1.1")
	check(t, "ipv4", v, ok, "192.168.1.1", true)

	if _, ok := IP("not-an-ip"); ok {
		t.Error("invalid IP reported valid")
	}
}

func TestIPv4IPv6(t *testing.T) {
	if v, ok := IPv4("10.0.0.1"); !ok || v != "10.0.0.1" {
		t.Errorf("IPv4 = (%q, %v)", v, ok)
	}
	if v, ok := IPv6("FE80::1"); !ok || v != "fe80::1" {
		t.Errorf("IPv6 = (%q, %v)", v, ok)
	}
	// Cross-type: an IPv4 is not a valid IPv6.
	if _, ok := IPv6("10.0.0.1"); ok {
		t.Error("IPv4 accepted as IPv6")
	}
}

func TestDomainHostname(t *testing.T) {
	v, ok := Domain("  Example.COM ")
	check(t, "domain lower", v, ok, "example.com", true)

	v, ok = Hostname("MyHost.Local")
	check(t, "hostname lower", v, ok, "myhost.local", true)
}

func TestBase64(t *testing.T) {
	// Line-wrapped base64 has its whitespace removed.
	v, ok := Base64("aGVsbG8g\nd29ybGQ=")
	check(t, "base64 unwrap", v, ok, "aGVsbG8gd29ybGQ=", true)

	v, ok = Base64URL("aGVsbG8gd29ybGQ")
	if !ok {
		t.Errorf("Base64URL = (%q, %v)", v, ok)
	}
}

func TestHexColor(t *testing.T) {
	v, ok := HexColor("#AABBCC")
	check(t, "hexcolor lower", v, ok, "#aabbcc", true)

	// is.HexColor accepts a bare hex triplet, so norm mirrors that; a missing
	// "#" is never invented, only lowercased.
	if v, ok := HexColor("AABBCC"); v != "aabbcc" {
		t.Errorf("HexColor bare = (%q, %v)", v, ok)
	}
}

func TestFilterOnly(t *testing.T) {
	if got := AlphaOnly("a1b2-c3!"); got != "abc" {
		t.Errorf("AlphaOnly = %q", got)
	}
	if got := AlnumOnly("a1b2-c3!"); got != "a1b2c3" {
		t.Errorf("AlnumOnly = %q", got)
	}
	if got := DigitsOnly("+1 (415) 555-2671"); got != "14155552671" {
		t.Errorf("DigitsOnly = %q", got)
	}
}

func TestAlnumOnlyKeepsNumbers(t *testing.T) {
	// is.Alnum accepts any Unicode number; AlnumOnly must keep them too.
	if got := AlnumOnly("aⅣb"); got != "aⅣb" {
		t.Fatalf("AlnumOnly dropped a numeric: %q", got)
	}
	// DigitsOnly stays decimal-only (matches is.Digit).
	if got := DigitsOnly("aⅣb1"); got != "1" {
		t.Fatalf("DigitsOnly = %q", got)
	}
}

func TestIPv6ZoneNotCanonicalized(t *testing.T) {
	// is rejects zoned addresses; norm must return the input unchanged, not a
	// canonicalized-but-invalid value.
	v, ok := IPv6("FE80::1%eth0")
	if ok {
		t.Fatalf("zoned IPv6 reported valid: %q", v)
	}
	if v != "FE80::1%eth0" {
		t.Fatalf("zoned IPv6 was altered: %q", v)
	}
}

// Any whitespace is grouping, not only the ASCII space: numbers pasted from a
// page are often grouped with no-break spaces or tabs.
func TestGroupingWhitespace(t *testing.T) {
	cases := []struct {
		fn   func(string) (string, bool)
		in   string
		want string
	}{
		{func(s string) (string, bool) { return BankCard(s) }, "4111\u00a01111\t1111\u202f1111", "4111111111111111"},
		{E164, "+1\u00a0(415)\u00a0555-2671", "+14155552671"},
		{Phone, "+1\t415\u2009555\u00a02671", "+14155552671"},
		{IMSI, "310\u00a0150\t123456789", "310150123456789"},
		{MAC, "00\u00a01a\t2b 3c 4d 5e", "00:1a:2b:3c:4d:5e"},
	}
	for _, c := range cases {
		if got, ok := c.fn(c.in); got != c.want || !ok {
			t.Errorf("%q -> %q, %v; want %q, true", c.in, got, ok, c.want)
		}
	}
}

// Only a leading scheme marks the authority. A "://" further in the value is
// data, and everything before it must stay byte for byte.
func TestURLWithoutLeadingScheme(t *testing.T) {
	for _, in := range []string{
		"Example.com/Path?u=http://X",
		"mailto:Bob@Example.com?x=http://Y",
		"//Host/Path?u=a://B",
		"ht tp://Example.com/A",
		"1http://Example.com",
		"://Example.com",
	} {
		if got, ok := URL(in); got != in || ok {
			t.Errorf("URL(%q) = %q, %v; want it unchanged and invalid", in, got, ok)
		}
	}
	for in, want := range map[string]string{
		"HTTP://User:Pass@EXAMPLE.com:80/Path?Q=A#F": "http://User:Pass@example.com:80/Path?Q=A#F",
		"Git+SSH://Host.Example/Repo":                "git+ssh://host.example/Repo",
		"https://Example.com/?next=HTTP://Other/A":   "https://example.com/?next=HTTP://Other/A",
	} {
		if got, _ := URL(in); got != want {
			t.Errorf("URL(%q) = %q, want %q", in, got, want)
		}
	}
}
