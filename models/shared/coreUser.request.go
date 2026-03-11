package core

type FilterRequestModelUser struct {
	// description: Config filter
	Config ConfigFilter `json:"config"`

	// description: Filter of pending data
	Filter FilterModelUser `json:"filter"`
}
