package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"taladsync/internal/domain"
)

type mockShopUserRepo struct {
	user        *domain.User
	findErr     error
	updateErr   error
	updateCalls int
	lastUserID  uint
	lastProfile domain.ShopProfile
}

func (m *mockShopUserRepo) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	return m.user, m.findErr
}

func (m *mockShopUserRepo) UpdateShopProfile(ctx context.Context, userID uint, p domain.ShopProfile) error {
	m.updateCalls++
	m.lastUserID = userID
	m.lastProfile = p
	return m.updateErr
}

type mockZoneRepo struct {
	zones []string
	err   error
}

func (m mockZoneRepo) ListZones(ctx context.Context) ([]string, error) {
	return m.zones, m.err
}

func validProfile() domain.ShopProfile {
	return domain.ShopProfile{
		ShopName:    "ร้านผักป้าแดง",
		Zone:        "โซน B",
		ProductType: "ผัก",
		OwnerName:   "ป้าแดง",
		Phone:       "0812345678",
	}
}

func TestGetProfile(t *testing.T) {
	users := &mockShopUserRepo{user: &domain.User{
		Name: "ป้าแดง", Phone: "0812345678",
		ShopName: "ร้านผักป้าแดง", Zone: "โซน B", ProductType: "ผัก", LineID: "@padaeng",
	}}
	uc := NewShopUsecase(users, mockZoneRepo{})

	profile, err := uc.GetProfile(context.Background(), 16)
	require.NoError(t, err)
	require.Equal(t, domain.ShopProfile{
		ShopName: "ร้านผักป้าแดง", Zone: "โซน B", ProductType: "ผัก",
		OwnerName: "ป้าแดง", Phone: "0812345678", LineID: "@padaeng",
	}, profile)
}

func TestGetProfile_UserNotFound(t *testing.T) {
	users := &mockShopUserRepo{findErr: domain.ErrUserNotFound}
	uc := NewShopUsecase(users, mockZoneRepo{})

	_, err := uc.GetProfile(context.Background(), 99)
	require.ErrorIs(t, err, domain.ErrUserNotFound)
}

func TestUpdateProfile(t *testing.T) {
	dbErr := errors.New("db down")

	tests := []struct {
		description  string
		edit         func(p *domain.ShopProfile)
		zones        mockZoneRepo
		updateErr    error
		expectErr    error
		expectUpdate bool
	}{
		{
			description:  "valid profile is saved",
			edit:         func(p *domain.ShopProfile) {},
			zones:        mockZoneRepo{zones: []string{"โซน A", "โซน B"}},
			expectUpdate: true,
		},
		{
			description: "unknown product type",
			edit:        func(p *domain.ShopProfile) { p.ProductType = "เครื่องประดับ" },
			zones:       mockZoneRepo{zones: []string{"โซน A", "โซน B"}},
			expectErr:   domain.ErrInvalidProductType,
		},
		{
			description: "zone that does not exist",
			edit:        func(p *domain.ShopProfile) { p.Zone = "โซน Z" },
			zones:       mockZoneRepo{zones: []string{"โซน A", "โซน B"}},
			expectErr:   domain.ErrInvalidZone,
		},
		{
			description: "zone lookup fails",
			edit:        func(p *domain.ShopProfile) {},
			zones:       mockZoneRepo{err: dbErr},
			expectErr:   dbErr,
		},
		{
			description:  "user not found on update",
			edit:         func(p *domain.ShopProfile) {},
			zones:        mockZoneRepo{zones: []string{"โซน B"}},
			updateErr:    domain.ErrUserNotFound,
			expectErr:    domain.ErrUserNotFound,
			expectUpdate: true,
		},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			users := &mockShopUserRepo{updateErr: test.updateErr}
			uc := NewShopUsecase(users, test.zones)

			profile := validProfile()
			test.edit(&profile)

			err := uc.UpdateProfile(context.Background(), 16, profile)
			if test.expectErr != nil {
				require.ErrorIs(t, err, test.expectErr)
			} else {
				require.NoError(t, err)
			}

			if test.expectUpdate {
				require.Equal(t, 1, users.updateCalls)
				require.Equal(t, uint(16), users.lastUserID)
				require.Equal(t, profile, users.lastProfile)
			} else {
				require.Equal(t, 0, users.updateCalls)
			}
		})
	}
}
