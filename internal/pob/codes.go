package pob

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/base64"
	"encoding/xml"
	"io"
	"strings"
)

// DecodeBuild turns a Path of Building code (or its XML) into build XML.
func DecodeBuild(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ErrNoCode
	}
	if strings.HasPrefix(s, "<") {
		return s, nil
	}
	if strings.HasPrefix(strings.ToLower(s), "http") {
		return "", ErrLink
	}
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, s)
	s = strings.TrimRight(strings.NewReplacer("-", "+", "_", "/").Replace(s), "=")
	raw, err := base64.RawStdEncoding.DecodeString(s)
	if err != nil {
		return "", ErrNotCode
	}
	var r io.ReadCloser
	if zr, err := zlib.NewReader(bytes.NewReader(raw)); err == nil {
		r = zr
	} else {
		r = flate.NewReader(bytes.NewReader(raw))
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 64<<20))
	if err != nil || !bytes.Contains(data, []byte("<PathOfBuilding")) {
		return "", ErrNotCode
	}
	return string(data), nil
}

// EncodeBuild makes a Path of Building code from build XML (zlib, base64
// with - and _), as PoB writes one.
func EncodeBuild(buildXML string) string {
	var b bytes.Buffer
	zw := zlib.NewWriter(&b)
	zw.Write([]byte(buildXML))
	zw.Close()
	return strings.NewReplacer("+", "-", "/", "_").Replace(base64.StdEncoding.EncodeToString(b.Bytes()))
}

// savedStats reads the PlayerStat values PoB stored in the code when it was made.
func savedStats(buildXML string) map[string]string {
	var doc struct {
		Build struct {
			Stats []struct {
				Stat  string `xml:"stat,attr"`
				Value string `xml:"value,attr"`
			} `xml:"PlayerStat"`
		} `xml:"Build"`
	}
	out := map[string]string{}
	if xml.Unmarshal([]byte(buildXML), &doc) == nil {
		for _, s := range doc.Build.Stats {
			out[s.Stat] = s.Value
		}
	}
	return out
}

// itemCount is how many items the build XML holds.
func itemCount(buildXML string) int { return strings.Count(buildXML, "<Item ") }
