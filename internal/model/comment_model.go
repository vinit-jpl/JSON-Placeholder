package model

type CommentModel struct {
	PostID int    `json:"post_id"`
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Body   string `json:"body"`
}
