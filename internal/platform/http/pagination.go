package http

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Cursor struct {
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

func ParseCursor(r *http.Request) (*Cursor, error) {
	cursor := &Cursor{Limit: 100}

	if c := r.URL.Query().Get("cursor"); c != "" {
		decoded, err := base64.URLEncoding.DecodeString(c)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor")
		}
		if err := json.Unmarshal(decoded, cursor); err != nil {
			return nil, fmt.Errorf("invalid cursor format")
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		limit, err := strconv.Atoi(l)
		if err != nil || limit < 1 || limit > 1000 {
			return nil, fmt.Errorf("limit must be 1-1000")
		}
		cursor.Limit = limit
	}

	return cursor, nil
}

func EncodeCursor(cursor *Cursor) string {
	data, _ := json.Marshal(cursor)
	return base64.URLEncoding.EncodeToString(data)
}

func NewPaginatedResponse(data interface{}, hasMore bool, cursor *Cursor) PaginatedResponse {
	resp := PaginatedResponse{Data: data, HasMore: hasMore}
	if hasMore {
		next := &Cursor{Offset: cursor.Offset + cursor.Limit, Limit: cursor.Limit}
		resp.NextCursor = EncodeCursor(next)
	}
	return resp
}
