import { z } from "zod";
import { TICKET_TYPES } from "@/lib/constants";

export const publicTicketSchema = z.object({
  reporter_name: z.string().min(1, "Name is required"),
  reporter_email: z.string().email("Valid email is required"),
  reporter_phone: z.string().optional(),
  title: z.string().min(3, "Title must be at least 3 characters"),
  type: z.enum(TICKET_TYPES, { error: "Please select a ticket type" }),
  description: z.string().min(10, "Description must be at least 10 characters"),
  website_url: z.string().optional(), // honeypot
});

export type PublicTicketFormValues = z.infer<typeof publicTicketSchema>;
