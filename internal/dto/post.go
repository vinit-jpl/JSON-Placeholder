package dto

type (
	GetPostResponse struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	GetPostByIDResponse struct {
		ID       int          `json:"id"`
		Title    string       `json:"title"`
		Body     string       `json:"body"`
		Comments []CommentDTO `json:"comments"`
	}

	CommentDTO struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Body  string `json:"body"`
	}
)
