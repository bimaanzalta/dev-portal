export interface PublicProject {
  name: string;
  slug: string;
  title?: string;
  description?: string;
  success_message?: string;
}

export interface PublicTicketResult {
  ticket_number: string;
  success_message?: string;
}
