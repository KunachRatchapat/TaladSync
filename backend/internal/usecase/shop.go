package usecase

import (
	"context"
	"slices"

	"taladsync/internal/domain"
)

type ShopProfileRepository interface {
	FindByID(ctx context.Context, id uint) (*domain.User, error)
	UpdateShopProfile(ctx context.Context, userID uint, p domain.ShopProfile) error
}

type ShopUsecase struct {
	users  ShopProfileRepository
	stalls StallRepository
}

func NewShopUsecase(users ShopProfileRepository, stalls StallRepository) *ShopUsecase {
	return &ShopUsecase{users: users, stalls: stalls}
}

func (u *ShopUsecase) GetProfile(ctx context.Context, userID uint) (domain.ShopProfile, error) {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		return domain.ShopProfile{}, err
	}
	return domain.ShopProfile{
		ShopName:    user.ShopName,
		Zone:        user.Zone,
		ProductType: user.ProductType,
		OwnerName:   user.Name,
		Phone:       user.Phone,
		LineID:      user.LineID,
	}, nil
}

func (u *ShopUsecase) UpdateProfile(ctx context.Context, userID uint, p domain.ShopProfile) error {
	if !slices.Contains(domain.ProductTypes, p.ProductType) {
		return domain.ErrInvalidProductType
	}

	zones, err := u.stalls.ListZones(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(zones, p.Zone) {
		return domain.ErrInvalidZone
	}

	return u.users.UpdateShopProfile(ctx, userID, p)
}
