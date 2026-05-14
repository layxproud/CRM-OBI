package model

import "time"

// Лента новостей

type News struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Excerpt   *string   `json:"excerpt,omitempty"`
	Content   *string   `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type PostNewsRequest struct {
	Title   string  `json:"title"`
	Excerpt *string `json:"excerpt,omitempty"`
	Content *string `json:"content,omitempty"`
}

type UpdateNewsRequest struct {
	Title   string `json:"title"`
	Excerpt string `json:"excerpt"`
	Content string `json:"content"`
}

type DeleteNewsRequest struct {
	ID int `json:"id"`
}

type PostNewsResponse struct {
	ID int `json:"id"`
}

// Регламенты и НПА

type Document struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
	Link  string `json:"link"`
}

type PostDocumentRequest struct {
	Title string `json:"title"`
	Type  string `json:"type"`
	Link  string `json:"link"`
}

type PostDocumentResponse struct {
	ID int `json:"id"`
}
