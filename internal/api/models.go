// Package api contains the HTTP handlers and server wiring for the starter.
package api

import "time"

// Widget is the public representation of a widget.
type Widget struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CreateWidgetRequest is the body of POST /api/widgets.
type CreateWidgetRequest struct {
	Name string `json:"name" validate:"required,min=1,max=80"`
}

// UpdateWidgetRequest is the body of PATCH /api/widgets/{id}.
type UpdateWidgetRequest struct {
	ID   string  `path:"id" validate:"required"`
	Name *string `json:"name" validate:"omitempty,min=1,max=80"`
}

// WidgetPathRequest is the request for routes addressing a single widget.
type WidgetPathRequest struct {
	ID string `path:"id" validate:"required"`
}

// ListWidgetsRequest is the query for GET /api/widgets.
type ListWidgetsRequest struct {
	Limit *int `query:"limit" validate:"min=1,max=100"`
}

// WidgetListResponse is the body of GET /api/widgets.
type WidgetListResponse struct {
	Widgets []Widget `json:"widgets"`
}

// DataResponse is a generic JSON envelope for simple payloads.
type DataResponse[T any] struct {
	Data T `json:"data"`
}
