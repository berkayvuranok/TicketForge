package mapper

import (
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
)

func UserToResponse(u *entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:            u.ID.String(),
		Email:         u.Email,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		FullName:      u.FullName(),
		Phone:         u.Phone,
		AvatarURL:     u.AvatarURL,
		Role:          string(u.Role),
		EmailVerified: u.EmailVerified,
	}
}

func EventToResponse(e *entity.Event) map[string]interface{} {
	resp := map[string]interface{}{
		"id":              e.ID.String(),
		"organization_id": e.OrganizationID.String(),
		"venue_id":        e.VenueID.String(),
		"organizer_id":    e.OrganizerID.String(),
		"title":           e.Title,
		"slug":            e.Slug,
		"description":     e.Description,
		"capacity":        e.Capacity,
		"start_date":      e.StartDate.Format(time.RFC3339),
		"end_date":        e.EndDate.Format(time.RFC3339),
		"status":          e.Status,
		"created_at":      e.CreatedAt.Format(time.RFC3339),
	}
	if e.BannerURL != nil {
		resp["banner_url"] = *e.BannerURL
	}
	if e.CategoryID != nil {
		resp["category_id"] = e.CategoryID.String()
	}
	if e.Category != nil {
		resp["category"] = map[string]interface{}{
			"id":   e.Category.ID.String(),
			"name": e.Category.Name,
			"slug": e.Category.Slug,
		}
	}
	if e.Venue.ID != uuid.Nil {
		resp["venue"] = VenueToResponse(&e.Venue)
	}
	if len(e.TicketTypes) > 0 {
		types := make([]map[string]interface{}, len(e.TicketTypes))
		var minPrice int64
		for i, tt := range e.TicketTypes {
			if i == 0 || tt.Price < minPrice {
				minPrice = tt.Price
			}
			types[i] = map[string]interface{}{
				"id":                 tt.ID.String(),
				"name":               tt.Name,
				"kind":               tt.Kind,
				"price":              tt.Price,
				"currency":           tt.Currency,
				"quantity":           tt.Quantity,
				"sold_count":         tt.SoldCount,
				"available_quantity": tt.AvailableQuantity(),
				"max_per_order":      tt.MaxPerOrder,
			}
			if tt.Description != nil {
				types[i]["description"] = *tt.Description
			}
		}
		resp["ticket_types"] = types
		resp["price_from"] = minPrice
	}
	return resp
}

func VenueToResponse(v *entity.Venue) map[string]interface{} {
	resp := map[string]interface{}{
		"id":              v.ID.String(),
		"organization_id": v.OrganizationID.String(),
		"name":            v.Name,
		"capacity":        v.Capacity,
		"address_line1":   v.AddressLine1,
		"city":            v.City,
		"country":         v.Country,
		"postal_code":     v.PostalCode,
		"status":          v.Status,
	}
	if v.Description != nil {
		resp["description"] = *v.Description
	}
	return resp
}

func OrderToResponse(o *entity.Order) map[string]interface{} {
	items := make([]map[string]interface{}, len(o.Items))
	for i, item := range o.Items {
		items[i] = map[string]interface{}{
			"id":             item.ID.String(),
			"ticket_type_id": item.TicketTypeID.String(),
			"quantity":       item.Quantity,
			"unit_price":     item.UnitPrice,
			"total_price":    item.TotalPrice,
		}
	}

	resp := map[string]interface{}{
		"id":              o.ID.String(),
		"order_number":    o.OrderNumber,
		"status":          o.Status,
		"subtotal_amount": o.SubtotalAmount,
		"discount_amount": o.DiscountAmount,
		"total_amount":    o.TotalAmount,
		"currency":        o.Currency,
		"items":           items,
		"created_at":      o.CreatedAt.Format(time.RFC3339),
	}
	if o.InvoiceNumber != nil {
		resp["invoice_number"] = *o.InvoiceNumber
	}
	return resp
}

func TicketToResponse(t *entity.Ticket, qrBase64 string) map[string]interface{} {
	resp := map[string]interface{}{
		"id":          t.ID.String(),
		"ticket_code": t.TicketCode,
		"status":      t.Status,
		"event_id":    t.EventID.String(),
		"created_at":  t.CreatedAt.Format(time.RFC3339),
	}
	if qrBase64 != "" {
		resp["qr_code"] = qrBase64
	}
	if t.CheckedInAt != nil {
		resp["checked_in_at"] = t.CheckedInAt.Format(time.RFC3339)
	}
	return resp
}
