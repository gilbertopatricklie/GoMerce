package handler

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"gomerce/internal/model"
	"gomerce/internal/response"
	"gomerce/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

//Request Data Transfer Object (DTO) or a struct that will be used to receive or send data within API
//This struct make sure client can only send field that is allowed, not allowed example: (id, created at)
type CreateProductRequest struct {
	Name 		string	`json:"name" binding:"required"`
	Price		int64	`json:"price" binding:"gt=0"`
	Stock		int		`json:"stock" binding:"gte=0"`
	Description	string 	`json:"description"`
}

//Same as above, just for updating.
type UpdateProductRequest struct {
	Name 		string	`json:"name" binding:"required"`
	Price		int64	`json:"price" binding:"gt=0"`
	Stock		int		`json:"stock" binding:"gte=0"`
	Description	string 	`json:"description"`
}

type ProductHandler struct{
	service *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: productService,
	}
}

//Function for client to create request, with validator so client couldn't send wrong data
func (h *ProductHandler) Create(c *gin.Context) {
	var request CreateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		var validationErrors validator.ValidationErrors
		//checks if error from validation
		if errors.As(err, &validationErrors) {
			//This line do : read validation error, take field name from JSON tag, choose error message, return err
			details := validationDetails(request, validationErrors)
			
			response.Fail(c, 400, "VALIDATION_ERROR", "Request Validation Failed", details)

			return
		}
		//if the error doesnt comes from validation, assume json is invalid (typos/anything else)
		response.Fail(c, 400, "INVALID_JSON", "Invalid Request Body", nil)
		
		return
	}
	//Checks if name that is given is empty space or just space
	request.Name = strings.TrimSpace(request.Name)

	if request.Name == "" {
		response.Fail(c, 400, "VALIDATION_ERROR", "Request Validation Failed",
					  map[string]string{"name":"This field is required"})

		return
	}

	product := &model.Product{
		Name: request.Name,
		Price: request.Price,
		Stock: request.Stock,
		Description: &request.Description,
	}

	if err := h.service.Create(c.Request.Context(), product); err != nil {
		response.Fail(c, 500, "INTERNAL_SERVER_ERROR", "Failed To Create Product, perhaps already exist?", nil)

		return
	}
	
	//if success or nothing went wrong returns 201 status created
	response.Success(c, 201, product)
}

//Helper function, converts  Go Struct field like name to json format. i.e (Name -> name or Price -> price)
func getJSONFieldName(request any, fieldName string) string {
	requestType := reflect.TypeOf(request)

	field, ok := requestType.FieldByName(fieldName)

	if !ok {
		return fieldName
	}

	jsonTag := field.Tag.Get("json")

	if jsonTag == "" {
		return fieldName
	} 

	return strings.Split(jsonTag, ",")[0]
}

//If error comes from validation, this function gives the details based on what went wrong
func validationDetails(request any, validationErrors validator.ValidationErrors) map[string]string {
	details := make(map[string]string)

	for _, fieldErr := range validationErrors {
		field := getJSONFieldName(request, fieldErr.Field())

		switch fieldErr.Tag() {
        case "required":
            details[field] = "This field is required"
        case "gt":
            details[field] = "Must be greater than zero"
        case "gte":
            details[field] = "Must be zero or greater"
        }
	}

	return details
}

//This method is to get all products with pagination, filter and sorting
func (h *ProductHandler) GetAll(c *gin.Context) {
	//If user didnt submit pagination/filtering/sorting, default page is 1, so first page will always be shown
    page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
    if err != nil || page < 1 {
        response.Fail(c, 400, "INVALID_PAGE", "Page not valid", nil)
        return
    }

	//If user didnt submit pagination/filtering/sorting, prodcut per page default is 10. so 10 product is fetched and shown
    perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "10"))
    if err != nil || perPage < 1 || perPage > 100 {
        response.Fail(c, 400, "INVALID PER_PAGE", "Total product per page must be in range 1-100", nil)
        return
    }

    search := strings.TrimSpace(c.Query("search"))
	//If user didnt submit pagination/filtering/sorting, default sort column is id
    sortBy := c.DefaultQuery("sort_by", "id")
    allowedSortBy := map[string]bool{
        "id":         true,
        "name":       true,
        "price":      true,
        "created_at": true,
        "updated_at": true,
    }

    if !allowedSortBy[sortBy] {
        response.Fail(c, 400, "INVALID SORT_BY", "Sort by column is invalid", nil)
        return
    }
	//If user didnt submit pagination/filtering/sorting, default sorting value is asc/ascending (lowest to highest)
    sortOrder := strings.ToLower(c.DefaultQuery("sort_order", "asc"))
    if sortOrder != "asc" && sortOrder != "desc" {
        response.Fail(c, 400, "INVALID SORT_ORDER", "Sort order is either asc or desc", nil)
        return
    }

    var isActive *bool

    if value, exists := c.GetQuery("is_active"); exists {
        parsed, err := strconv.ParseBool(value)
        if err != nil {
            response.Fail(c, 400, "INVALID IS_ACTIVE", "Boolean value not valid", nil)
            return
        }

        isActive = &parsed
    }

    filter := model.ProductFilter{
        Page:      page,
        PerPage:   perPage,
        Search:    search,
        SortBy:    sortBy,
        SortOrder: sortOrder,
        IsActive:  isActive,
    }

    products, total, err := h.service.GetAll(
        c.Request.Context(),
        filter,
    )

    if err != nil {
        response.Fail(c, 500, "GET_PRODUCTS_FAILED", "Failed to fetch products", nil)
        return
    }

    totalPages := int64(0)

    if total > 0 {
        totalPages = (total + int64(perPage) - 1) / int64(perPage)
    }

    response.Success(c, 200, gin.H{
        "items": products,
        "pagination": gin.H{
            "page":        page,
            "per_page":    perPage,
            "total_items": total,
            "total_pages": totalPages,
        },
    })
}


func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		response.Fail(c, 400, "INVALID_PRODUCT_ID", "Product ID Must be A Positive Integer", nil)

		return
	}

	product, err := h.service.GetByID(c.Request.Context(), id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Fail(c, 404, "PRODUCT_NOT_FOUND", "Product Not Found", nil)

			return
		}

		response.Fail(c, 500, "INTERNAL_SERVER_ERROR", "Failed To Retrieve Product", nil)

		return
	}

	response.Success(c, 200, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		response.Fail(c, 400, "INVALID_PRODUCT_ID", "Product ID Must be A Positive Integer", nil)

		return
	}

	var request UpdateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		var validationErrors validator.ValidationErrors

		if errors.As(err, &validationErrors) {
			details := validationDetails(request, validationErrors)

			response.Fail(c, 400, "VALIDATION_ERROR", "Request Validation Failed", details)

			return
		}

		response.Fail(c, 400, "INVALID_JSON", "Invalid Body Request", nil)

		return
	}

	request.Name = strings.TrimSpace(request.Name)

	if request.Name == "" {
		response.Fail(c, 400, "VALIDATION_ERROR", "Request Validation Error", map[string]string{"name":"Field required"})

		return
	}

	product := &model.Product{
		ID:    id,
        Name:  request.Name,
        Price: request.Price,
        Stock: request.Stock,
		Description: &request.Description,
	}

	if err := h.service.Update(c.Request.Context(), product); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Fail(c, 404, "PRODUCT_NOT_FOUND", "Product Not Found", nil)

			return
		}

		response.Fail(c, 500, "INTERNAL_SERVER_ERROR", "Failed To Update Product", nil)

		return
	}

	response.Success(c, 200, gin.H{"message": "Product updated successfully"})
}

func (h *ProductHandler) Delete(c *gin.Context){
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		response.Fail(c, 400, "INVALID_PRODUCT_ID", "Product ID Must be A Positive Integer", nil)

		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Fail(c, 404, "PRODUCT_NOT_FOUND", "Product Not Found", nil)

			return
		}

		response.Fail(c, 500, "INTERNAL_SERVER_ERROR", "Failed To Delete Product", nil)

		return
	}

	c.Status(204)
}