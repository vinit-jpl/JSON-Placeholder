package service

import (
	"encoding/json"
	"fmt"
	"json-placeholder-practice/internal/config"
	"json-placeholder-practice/internal/dto"
	"json-placeholder-practice/internal/model"
	"net/http"
)

func GetAllPosts(cfg *config.Config) ([]dto.GetPostResponse, error) {

	url := cfg.PostsURL
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var posts []model.PostModel

	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, err
	}

	fmt.Println(len(posts))
	var response []dto.GetPostResponse

	for _, post := range posts {
		response = append(response, dto.GetPostResponse{
			ID:    post.ID,
			Title: post.Title,
			Body:  post.Body[:50] + "...",
		})
	}

	return response, nil
}

func GetPostByIDWithComments(cfg *config.Config, id int) (*dto.GetPostByIDResponse, error) {

	// url := cfg.PostsURL
	url := fmt.Sprintf("%s/%d", cfg.PostsURL, id)
	// fmt.Println(url)
	resp, err := http.Get(url)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var post model.PostModel

	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return nil, err
	}

	comments, err := GetCommentsByPostID(cfg, id)
	if err != nil {
		return nil, err
	}

	return &dto.GetPostByIDResponse{
		ID:       post.ID,
		Title:    post.Title,
		Body:     post.Body,
		Comments: comments,
	}, nil

}

func GetCommentsByPostID(cfg *config.Config, postID int) ([]dto.CommentDTO, error) {

	url := fmt.Sprintf("%s/%d/comments", cfg.PostsURL, postID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var comments []model.CommentModel

	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		return nil, err
	}

	var response []dto.CommentDTO

	for _, comment := range comments {
		response = append(response, dto.CommentDTO{
			ID:    comment.ID,
			Name:  comment.Name,
			Email: comment.Email,
			Body:  comment.Body,
		})
	}

	return response, nil
}
