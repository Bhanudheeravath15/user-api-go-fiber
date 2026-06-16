package model

// CreateUserRequest is the JSON body for POST /users.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob"  validate:"required,datetime=2006-01-02,dob_not_future"`
}

// UpdateUserRequest is the JSON body for PUT /users/:id.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob"  validate:"required,datetime=2006-01-02,dob_not_future"`
}

// UserResponse is returned for single-user endpoints. Age is calculated
// dynamically and is not stored.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// ListUsersResponse wraps the paginated list with metadata.
type ListUsersResponse struct {
	Data       []UserResponse `json:"data"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ErrorResponse is the standard error envelope.
type ErrorResponse struct {
	Error string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}
