package http

type Response struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ListSentMessagesResponse struct {
	NextCursor *string           `json:"next_cursor,omitempty"`
	Messages   []MessageResponse `json:"messages"`
	Limit      int               `json:"limit"`
}

type MessageResponse struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Recipient  string  `json:"recipient"`
	Status     string  `json:"status"`
	ExternalID *string `json:"external_id,omitempty"`
	SentAt     *string `json:"sent_at,omitempty"`
	CreatedAt  string  `json:"created_at"`
}
