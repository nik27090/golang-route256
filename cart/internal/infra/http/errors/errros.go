package http_errors

const (
	ErrInternalServer                    = "Internal server error"
	ErrInvalidUserID                     = "Invalid User ID"
	ErrUserIDMustBeNaturalNumber         = "User ID must be a natural number (greater than zero)"
	ErrInvalidJSONBody                   = "Invalid JSON body"
	ErrInvalidSkuID                      = "Invalid SKU ID"
	ErrSkuIDMustBeNaturalNumber          = "SKU must be a natural number (greater than zero)"
	ErrCountMustBeNaturalNumber          = "Count must be a natural number (greater than zero)"
	ErrCartNotFound                      = "Cart not found"
	ErrSkuMustExistInProductService      = "SKU must exist in the product-service"
	ErrProductGreaterQuantityThanInStock = "It is impossible to add a product in quantity greater than what is in stock"
	ErrInvalidRequest                    = "Invalid request"
)
