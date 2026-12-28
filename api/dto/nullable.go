package dto

import "encoding/json"

// Nullable is a field of an update request that can be removed. It tells a field
// that is not in the request (Set is false: keep the stored value) from an explicit
// null (Set is true and Value is nil: remove it).
type Nullable[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON runs only when the field is in the request, also when it is null.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	n.Set = true
	return json.Unmarshal(data, &n.Value)
}
