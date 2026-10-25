package handler

import (
	"github.com/gofiber/fiber/v2"

	"taladsync/internal/domain"
	"taladsync/internal/middleware"
	"taladsync/internal/usecase"
)

type ShopHandler struct {
	uc *usecase.ShopUsecase
}

func NewShopHandler(uc *usecase.ShopUsecase) *ShopHandler {
	return &ShopHandler{uc: uc}
}

type shopRequest struct {
	ShopName    string `json:"shopName"`
	Zone        string `json:"zone"`
	ProductType string `json:"productType"`
	OwnerName   string `json:"ownerName"`
	Phone       string `json:"phone"`
	LineID      string `json:"lineId"`
}

func (r shopRequest) clean() (domain.ShopProfile, bool) {
	shopName, okShop := cleanText(r.ShopName, maxTextLen)
	zone, okZone := cleanText(r.Zone, maxShortTextLen)
	productType, okType := cleanText(r.ProductType, maxShortTextLen)
	ownerName, okOwner := cleanText(r.OwnerName, maxTextLen)
	phone, okPhone := cleanPhone(r.Phone)
	lineID, okLine := cleanOptionalText(r.LineID, maxShortTextLen)

	if !okShop || !okZone || !okType || !okOwner || !okPhone || !okLine {
		return domain.ShopProfile{}, false
	}
	return domain.ShopProfile{
		ShopName:    shopName,
		Zone:        zone,
		ProductType: productType,
		OwnerName:   ownerName,
		Phone:       phone,
		LineID:      lineID,
	}, true
}

func (h *ShopHandler) Get(c *fiber.Ctx) error {
	claims, err := middleware.GetClaims(c)
	if err != nil {
		return RespondError(c, errUnauthorized)
	}

	profile, err := h.uc.GetProfile( c.Context(), claims.UserID)
	if err != nil {
		return RespondError(c, err)
	}

	return c.JSON(fiber.Map{"shop": profile})
}

func (h *ShopHandler) Update(c *fiber.Ctx) error {
	claims, err := middleware.GetClaims(c)
	if err != nil {
		return RespondError(c, errUnauthorized)
	}

	var req shopRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c)
	}
	profile, ok := req.clean()
	if !ok {
		return badRequest(c)
	}

	if err := h.uc.UpdateProfile(c.Context(), claims.UserID, profile); err != nil {
		return RespondError(c, err)
	}

	return c.JSON(fiber.Map{"shop": profile})
}
