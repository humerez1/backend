package core

type FilterModelUser struct {
	// description: Id
	// match_mode: in or empty
	// value: array of integer
	Id MatchModel `json:"id"`

	// description: FirstName
	// match_mode: in or empty
	// value: array of integer
	FirstName MatchModel `json:"first_name"`

	// description: LastName
	// match_mode: contains or empty
	// value: string
	LastName MatchModel `json:"last_name"`

	// // description: label
	// // match_mode: contains or empty
	// // value: string
	// //Label MatchModel `json:"email"`

	// description: email
	// match_mode: contains or empty
	// value: string
	Email MatchModel `json:"email"`

	// description: attributes
	// match_mode: contains or empty
	// value: string
	RoleId MatchModel `json:"role_id"`

	// description: status
	// match_mode: contains or empty
	// value: integer array
	Status MatchModel `json:"status"`

	// description: created_at
	// match_mode: contains or empty
	// value: integer array
	Created_at MatchModel `json:"created_at"`

	// description: applications
	// match_mode: in or empty
	// value: array of string
	Applications MatchModel `json:"applications"`

	// description: updated_at
	// match_mode: contains or empty
	// value: integer array
	Updated_at MatchModel `json:"updated_at"`
	Deleted_at MatchModel `json:"deleted_at"`
}
