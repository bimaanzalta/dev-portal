package comments

type CreateCommentRequest struct {
	Comment    string `json:"comment" binding:"required"`
	Visibility string `json:"visibility"`
}

type CommentResponse struct {
	ID         uint   `json:"id"`
	TicketID   uint   `json:"ticket_id"`
	UserID     uint   `json:"user_id"`
	UserName   string `json:"user_name"`
	AvatarURL  *string `json:"avatar_url"`
	Comment    string `json:"comment"`
	Visibility string `json:"visibility"`
	CreatedAt  string `json:"created_at"`
}

func ToCommentResponse(c *TicketComment) CommentResponse {
	return CommentResponse{
		ID:         c.ID,
		TicketID:   c.TicketID,
		UserID:     c.UserID,
		UserName:   c.User.Name,
		AvatarURL:  c.User.AvatarURL,
		Comment:    c.Comment,
		Visibility: c.Visibility,
		CreatedAt:  c.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func ToCommentResponseList(commentList []TicketComment) []CommentResponse {
	responses := make([]CommentResponse, len(commentList))
	for i, c := range commentList {
		responses[i] = ToCommentResponse(&c)
	}
	return responses
}
