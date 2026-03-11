package core

const (
	MatchModeEqual                = "equals"
	MatchModeLessThanOrEqualTo    = "lte"
	MatchModeGreaterThanOrEqualTo = "gte"
	MatchModeContains             = "contains"
	MatchModeNotEquals            = "notEquals"
	MatchModeIn                   = "in"
	MatchModeIsNot                = "isNot"
)

type ResponseCreate struct {
	Id int `json:"id"`
}

type MessageFail struct {
	Cause       string `json:"cause" example:"error"`
	Comment     string `json:"comment" example:"error"`
	Description string `json:"description" example:"error"`
	Source      string `json:"source" example:"error"`
	Action      string `json:"action" example:"error"`
	Code        string `json:"code" example:"chd-001"`
}

type ResponseSuccess struct {
	Status string `json:"status" example:"success"`
}

type ResponseSuccessFail struct {
	ResponseSuccess
	Id      int         `json:"id"`
	Message MessageFail `json:"message"`
}

type MatchModel struct {
	// description: equals, contains, in, lte (less than or equal to), gte (greater than or equal to)
	MatchMode string `json:"match_mode" example:"lte"`

	// string, integer or array values
	Value interface{} `json:"value"`
}
type MetaData struct {
	TotalRecords int `json:"total_records"`
	Page         int `json:"page"`
	Rows         int `json:"rows"`
}
type ResponseModel struct {
	Data     interface{} `json:"data"`
	Metadata MetaData    `json:"meta_data"`
}
type ConfigFilter struct {
	// description: Product_id, sku or qty
	SortField []SortField `json:"sort_field"`

	// format: int
	// description: init page 0
	Page int `json:"page" example:"1" valid:"required~Page required"`

	// format: int
	// required: true
	// description: num row by page, default 15
	Rows int `json:"rows" example:"15" valid:"required~Rows Page required"`

	// description: true: get array data for dropdowns, false: empty
	PopulateData bool `json:"populate_data" example:"false"`
}

type SortField struct {
	// description: string field value
	Field string `json:"field"`

	// format: int
	// description: -1 asc, 1 desc, 0 default
	Order int `json:"order"`
}

// type ProductImg struct {
// 	Main bool   `json:"main"`
// 	M    string `json:"m"` // medium
// 	S    string `json:"s"` // small
// }
