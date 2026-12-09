package response

type Response struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	StatusCode int    `json:"status_code"`
	Data       any    `json:"data,omitempty"`
}

// CursorResponse is used for lists with infinite scroll
type CursorResponse struct {
	Response           // embedded: success, message, statuscode, data
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

func NewResponse(message string, code int, data any) Response {
	return Response{Success: true, Message: message, StatusCode: code, Data: data}
}

func NewResponseError(message string, code int, detail error) Response {
	res := Response{Success: false, Message: message, StatusCode: code}
	if detail != nil {
		res.Data = map[string]string{"error": detail.Error()}
	}
	return res
}

func NewCursorResponse(message string, code int, data any, nextCursor *string, hasMore bool) CursorResponse {
	return CursorResponse{
		Response:   NewResponse(message, code, data),
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}
}
