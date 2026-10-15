package hawk


type Error map[string]any

type ErrorResponse struct {
    Error    string `json:"error"`
    Message  any    `json:"message"`
    Code     int    `json:"code"`
}

type SuccessResponse struct {
    Success   string  `json:"success"`
    Message   any     `json:"message"`
    Code      int     `json:"code"`
}