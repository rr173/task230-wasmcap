package parser

import "testing"

func TestParseAndDigestIsStable(t *testing.T) {
	source := `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"}],"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"host.log","kind":"direct","site":"0"}]}`
	a, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Parse(source)
	if err != nil || a.Digest != b.Digest {
		t.Fatalf("digest mismatch: %v %v", err, b.Digest)
	}
}

func TestRejectsUnknownIndirectTarget(t *testing.T) {
	source := `{"functions":[{"name":"main","entry":true}],"edges":[{"from":"main","to":"table","kind":"indirect","targets":["missing"]}]}`
	if _, err := Parse(source); err == nil {
		t.Fatal("expected unknown target")
	}
}
