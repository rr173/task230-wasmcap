package parser

// ExampleSource returns a deterministic descriptor used by the offline smoke test.
func ExampleSource() string {
	return `{"imports":[{"namespace":"host","name":"log","kind":"func","capability":"io.write"},{"namespace":"host","name":"clock","kind":"func","capability":"clock.read"}],"functions":[{"name":"main","exported":true,"entry":true},{"name":"helper"},{"name":"table_target"}],"edges":[{"from":"main","to":"helper","kind":"direct","site":"main:0"},{"from":"helper","to":"table","kind":"indirect","site":"helper:1","targets":["table_target","host.log"]},{"from":"table_target","to":"host.clock","kind":"direct","site":"table_target:0"}]}`
}
