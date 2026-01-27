package model

type CreateUserReq struct {
	Fullname string `json:"fullname"`
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

type CreateUserResp struct {
	User User `json:"user"`
}

type GetUserReq struct {
	Username string `json:"username"`
}

type ListUserReq struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type UpdateUserReq struct {
	Username string `json:"username"`
	Fullname string `json:"fullname"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
	Email    string `json:"email"`
	Active   bool   `json:"active"`
}
