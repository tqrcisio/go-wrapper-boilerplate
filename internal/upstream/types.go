package upstream

// Record is a placeholder for whatever the wrapper exposes. JSON tags on the
// left of the wire map upstream's raw names; the Go fields and the tags you
// return downstream use your own domain vocabulary, not the upstream one.
type Record struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
