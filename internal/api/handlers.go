package api

import (
	"errors"
	"net/http"

	zh "github.com/alexferl/zerohttp"
	"github.com/alexferl/zerohttp/openapi"

	"github.com/alexferl/zerohttp-starter/internal/store"
)

// Handler serves the widget endpoints.
type Handler struct {
	Store store.Store
}

// List returns widgets.
func (h *Handler) List(w http.ResponseWriter, r *http.Request, req *ListWidgetsRequest) (*WidgetListResponse, error) {
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}

	widgets, err := h.Store.ListWidgets(r.Context(), limit)
	if err != nil {
		return nil, err
	}

	out := make([]Widget, len(widgets))
	for i, widget := range widgets {
		out[i] = toWidget(widget)
	}
	return &WidgetListResponse{Widgets: out}, nil
}

// Create adds a widget.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request, req *CreateWidgetRequest) (*DataResponse[Widget], error) {
	widget, err := h.Store.CreateWidget(r.Context(), req.Name)
	if err != nil {
		return nil, err
	}
	return &DataResponse[Widget]{Data: toWidget(widget)}, nil
}

// Get returns a single widget.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request, req *WidgetPathRequest) (*DataResponse[Widget], error) {
	widget, err := h.Store.WidgetByID(r.Context(), req.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, widgetNotFound()
		}
		return nil, err
	}
	return &DataResponse[Widget]{Data: toWidget(widget)}, nil
}

// Update renames a widget.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request, req *UpdateWidgetRequest) (*DataResponse[Widget], error) {
	if req.Name == nil {
		return nil, zh.NewProblemDetail(http.StatusBadRequest, "Provide a name.")
	}

	widget, err := h.Store.UpdateWidget(r.Context(), req.ID, *req.Name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, widgetNotFound()
		}
		return nil, err
	}
	return &DataResponse[Widget]{Data: toWidget(widget)}, nil
}

// Delete removes a widget.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, req *WidgetPathRequest) (*openapi.NoContent, error) {
	if err := h.Store.DeleteWidget(r.Context(), req.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, widgetNotFound()
		}
		return nil, err
	}
	return &openapi.NoContent{}, nil
}

// RegisterRoutes registers the widget endpoints.
func (h *Handler) RegisterRoutes(api zh.Router) {
	api.GET("/api/widgets", openapi.Handler[ListWidgetsRequest, WidgetListResponse](
		openapi.Endpoint{
			OperationID: "listWidgets",
			Summary:     "List widgets",
			Tags:        []string{"widgets"},
		},
		h.List,
	))

	api.POST("/api/widgets", openapi.Handler[CreateWidgetRequest, DataResponse[Widget]](
		openapi.Endpoint{
			OperationID: "createWidget",
			Summary:     "Create a widget",
			Tags:        []string{"widgets"},
			Status:      http.StatusCreated,
		},
		h.Create,
	))

	api.GET("/api/widgets/{id}", openapi.Handler[WidgetPathRequest, DataResponse[Widget]](
		openapi.Endpoint{
			OperationID: "getWidget",
			Summary:     "Get a widget",
			Tags:        []string{"widgets"},
		},
		h.Get,
	))

	api.PATCH("/api/widgets/{id}", openapi.Handler[UpdateWidgetRequest, DataResponse[Widget]](
		openapi.Endpoint{
			OperationID: "updateWidget",
			Summary:     "Rename a widget",
			Tags:        []string{"widgets"},
		},
		h.Update,
	))

	api.DELETE("/api/widgets/{id}", openapi.Handler[WidgetPathRequest, openapi.NoContent](
		openapi.Endpoint{
			OperationID: "deleteWidget",
			Summary:     "Delete a widget",
			Tags:        []string{"widgets"},
		},
		h.Delete,
	))
}

func toWidget(w store.Widget) Widget {
	return Widget{
		ID:        w.ID,
		Name:      w.Name,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func widgetNotFound() error {
	return zh.NewProblemDetail(http.StatusNotFound, "Widget not found.")
}
