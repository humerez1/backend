package core

type FilterRequestModel struct {
	// description: Config filter
	Config ConfigFilter `json:"config"`

	// description: Filter of pending data
	Filter FilterModelTemplates `json:"filter"`
}
type FilterRequestModelUserr[T any] struct {
	// description: Config filter
	Config ConfigFilter `json:"config"`

	// description: Filter of pending data
	Filter T `json:"filter"`
}
