package doctor

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/HemanthGowda/hospital-management-go/internal/auth"
	"github.com/HemanthGowda/hospital-management-go/internal/domain"
	"github.com/HemanthGowda/hospital-management-go/internal/httpx"
	"github.com/HemanthGowda/hospital-management-go/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c fiber.Ctx) error {
	var request DoctorRequest
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleDoctor) {
		return domain.Forbidden()
	}

	if err := httpx.Decode(c, &request); err != nil {
		return err
	}

	response, err := h.service.Register(c.Context(), request)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, fiber.StatusCreated, response)
}

func (h *Handler) Get(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleDoctor, user.RolePatient) {
		return domain.Forbidden()
	}

	rawId := c.Params("id")

	decodedId, err := url.PathUnescape(rawId)
	if err != nil {
		return domain.BadRequest("Invalid Doctor Id")
	}

	id := strings.TrimSpace(decodedId)
	if id == "" {
		return domain.BadRequest("Doctor ID is required")
	}

	response, err := h.service.GetDoctorById(c.Context(), id)
	if err != nil {
		return domain.NotFound("Doctor not found")
	}

	return httpx.WriteJSON(c, fiber.StatusOK, response)
}

func (h *Handler) Search(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleDoctor, user.RolePatient) {
		return domain.Forbidden()
	}

	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		return domain.BadRequest("Doctor name is required")
	}

	page := 1
	limit := 20

	if value := c.Query("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return domain.BadRequest("Invalid page number")
		}
		page = parsed
	}

	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return domain.BadRequest("Invalid Limit")
		}
		limit = parsed
	}

	response, err := h.service.SearchDoctorByName(c.Context(), name, page, limit)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusOK, response)
}

func (h *Handler) Update(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleDoctor) {
		return domain.Forbidden()
	}

	rawId := c.Params("id")

	decodedId, err := url.PathUnescape(rawId)
	if err != nil {
		return domain.BadRequest("Invalid Doctor Id")
	}

	id := strings.TrimSpace(decodedId)
	if id == "" {
		return domain.BadRequest("Doctor ID is required")
	}

	var request DoctorRequest
	if err := httpx.Decode(c, &request); err != nil {
		return err
	}

	response, err := h.service.UpdateDoctor(c.Context(), id, request)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusOK, response)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleDoctor) {
		return domain.Forbidden()
	}
	rawId := c.Params("id")

	decodedId, err := url.PathUnescape(rawId)
	if err != nil {
		return domain.BadRequest("Invalid Doctor Id")
	}

	id := strings.TrimSpace(decodedId)
	if id == "" {
		return domain.BadRequest("Doctor ID is required")
	}

	response, err := h.service.DeleteDoctor(c.Context(), id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusOK, response)
}
