package public

// PublicProjectResponse is the minimal project info exposed to guests.
type PublicProjectResponse struct {
	Name               string  `json:"name"`
	Slug               string  `json:"slug"`
	Title              *string `json:"title"`
	Description        *string `json:"description"`
	SuccessMessage     *string `json:"success_message"`
}

// PublicTicketRequest is the form body for guest ticket submissions.
type PublicTicketRequest struct {
	ReporterName  string  `form:"reporter_name" binding:"required"`
	ReporterEmail string  `form:"reporter_email" binding:"required,email"`
	ReporterPhone string  `form:"reporter_phone"`
	Title         string  `form:"title" binding:"required"`
	Type          string  `form:"type" binding:"required"`
	Description   string  `form:"description" binding:"required"`
	// Honeypot — must be empty; filled submissions are silently dropped.
	WebsiteURL string `form:"website_url"`
}

// PublicTicketResponse is returned after a successful guest submission.
type PublicTicketResponse struct {
	TicketNumber   string  `json:"ticket_number"`
	SuccessMessage *string `json:"success_message"`
}
