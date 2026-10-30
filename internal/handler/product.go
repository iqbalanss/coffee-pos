package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/iqbalans/coffee-pos/internal/entity"
	"github.com/iqbalans/coffee-pos/internal/repository"
	"github.com/iqbalans/coffee-pos/internal/service"
	"github.com/iqbalans/coffee-pos/pkg/response"
	"github.com/iqbalans/coffee-pos/pkg/validator"
)

type PaginatedResponse struct {
	Items interface{} `json:"items"`
	Total int         `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
}

type ProductHandler struct {
	productService *service.ProductService
	validator      *validator.Validator
}

func NewProductHandler(productService *service.ProductService, v *validator.Validator) *ProductHandler {
	return &ProductHandler{
		productService: productService,
		validator:      v,
	}
}

func (h *ProductHandler) FindAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	filter := repository.ProductFilter{
		Search:     c.Query("search"),
		CategoryID: c.Query("category_id"),
		Page:       page,
		Limit:      limit,
	}

	if isActive := c.Query("is_active"); isActive != "" {
		value, err := strconv.ParseBool(isActive)
		if err != nil {
			response.BadRequest(c, "Parameter is_active harus berupa boolean")
			return
		}
		filter.IsActive = &value
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	products, total, err := h.productService.FindAll(c.Request.Context(), filter)
	if err != nil {
		response.InternalError(c, "Gagal mengambil data produk")
		return
	}

	paginatedResponse := PaginatedResponse{
		Items: products,
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
	}
	response.OK(c, "Berhasil", paginatedResponse)
}

func (h *ProductHandler) FindByID(c *gin.Context) {
	product, err := h.productService.FindByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.OK(c, "Berhasil", product)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req entity.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format request tidak valid")
		return
	}

	if errors := h.validator.Validate(req); errors != nil {
		response.ValidationError(c, errors)
		return
	}

	product, err := h.productService.Create(c.Request.Context(), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, "Produk berhasil dibuat", product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	var req entity.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format request tidak valid")
		return
	}

	if errors := h.validator.Validate(req); errors != nil {
		response.ValidationError(c, errors)
		return
	}

	product, err := h.productService.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, "Produk berhasil diupdate", product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	if err := h.productService.Delete(c.Request.Context(), c.Param("id")); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OK(c, "Produk berhasil dihapus", nil)
}
