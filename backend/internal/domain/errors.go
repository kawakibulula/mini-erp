package domain

type Error struct {
	Code      string `json:"code"`
	Message   string `json:"message,omitempty"`
	SKU       string `json:"sku,omitempty"`
	Available *int32 `json:"available,omitempty"`
}

func (e *Error) Error() string {
	return e.Code
}

func Invalid(message string) *Error {
	return &Error{Code: "VALIDATION_ERROR", Message: message}
}

func NotFound(message string) *Error {
	return &Error{Code: "NOT_FOUND", Message: message}
}

func InsufficientStock(sku string, available int32) *Error {
	return &Error{
		Code: "INSUFFICIENT_STOCK", Message: "There is insufficient stock.",
		SKU: sku, Available: &available,
	}
}
