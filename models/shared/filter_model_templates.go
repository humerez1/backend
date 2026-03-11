package core

type FilterModelTemplates struct {
	// description: Id
	// match_mode: in or empty
	// value: array of integer
	Id MatchModel `json:"id"`

	// description: Name
	// match_mode: in or empty
	// value: array of integer
	Name MatchModel `json:"name"`

	// description: Type_Repo
	// match_mode: contains or empty
	// value: string
	Type_Repo MatchModel `json:"type_report"`

	// // description: label
	// // match_mode: contains or empty
	// // value: string
	// Label MatchModel `json:"label"`

	// description: category
	// match_mode: contains or empty
	// value: string
	Category MatchModel `json:"category"`

	// description: attributes
	// match_mode: contains or empty
	// value: string
	Attributes MatchModel `json:"attributes"`

	// description: style
	// match_mode: contains or empty
	// value: string
	Style MatchModel `json:"style"`

	// // description: type
	// // match_mode: contains or empty
	// // value: string
	// Type MatchModel `json:"type"`

	// description: tag_name
	// match_mode: contains or empty
	// value: integer array
	Tag_Name MatchModel `json:"tag_name"`

	// description: removable
	// match_mode: contains or empty
	// value: integer array
	Removable MatchModel `json:"removable"`

	// description: draggable
	// match_mode: contains or empty
	// value: integer array
	Draggable MatchModel `json:"draggable"`

	// description: dropable
	// match_mode: contains or empty
	// value: integer array
	Dropable MatchModel `json:"dropable"`

	// description: body
	// match_mode: contains or empty
	// value: integer array
	Body MatchModel `json:"body"`

	// description: content
	// match_mode: contains or empty
	// value: integer array
	Content MatchModel `json:"content"`

	// description: columns
	// match_mode: contains or empty
	// value: integer array
	Columns MatchModel `json:"columns"`

	// description: placeholder
	// match_mode: contains or empty
	// value: integer array
	Placeholder MatchModel `json:"placeholder"`

	// description: data
	// match_mode: contains or empty
	// value: integer array
	Data MatchModel `json:"data"`

	// description: created_at
	// match_mode: contains or empty
	// value: integer array
	Created_at MatchModel `json:"created_at"`

	// description: updated_at
	// match_mode: contains or empty
	// value: integer array
	Updated_at MatchModel `json:"updated_at"`

	// description: format
	// match_mode: contains or empty
	// value: integer array
	Format MatchModel `json:"format"`
}
