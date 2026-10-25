package handler

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"taladsync/internal/domain"
)

func validShopRequest() shopRequest {
	return shopRequest{
		ShopName:    "ร้านผักป้าแดง",
		Zone:        "โซน B",
		ProductType: "ผัก",
		OwnerName:   "ป้าแดง",
		Phone:       "0812345678",
		LineID:      "@padaeng",
	}
}

func TestShopRequestClean(t *testing.T) {
	tests := []struct {
		description string
		edit        func(r *shopRequest)
		expectOK    bool
	}{
		{description: "valid request", edit: func(r *shopRequest) {}, expectOK: true},
		{description: "LINE ID is optional", edit: func(r *shopRequest) { r.LineID = "" }, expectOK: true},
		{description: "empty shop name", edit: func(r *shopRequest) { r.ShopName = "   " }, expectOK: false},
		{description: "empty zone", edit: func(r *shopRequest) { r.Zone = "" }, expectOK: false},
		{description: "empty product type", edit: func(r *shopRequest) { r.ProductType = "" }, expectOK: false},
		{description: "empty owner name", edit: func(r *shopRequest) { r.OwnerName = "" }, expectOK: false},
		{description: "shop name too long", edit: func(r *shopRequest) { r.ShopName = strings.Repeat("ก", 101) }, expectOK: false},
		{description: "LINE ID too long", edit: func(r *shopRequest) { r.LineID = strings.Repeat("a", 51) }, expectOK: false},
		{description: "phone with 9 digits", edit: func(r *shopRequest) { r.Phone = "081234567" }, expectOK: false},
		{description: "phone not starting with 0", edit: func(r *shopRequest) { r.Phone = "1812345678" }, expectOK: false},
		{description: "phone with letters", edit: func(r *shopRequest) { r.Phone = "08123abcde" }, expectOK: false},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			req := validShopRequest()
			test.edit(&req)

			_, ok := req.clean()
			require.Equal(t, test.expectOK, ok)
		})
	}
}

func TestShopRequestClean_TrimsSpaces(t *testing.T) {
	req := shopRequest{
		ShopName:    "  ร้านผักป้าแดง  ",
		Zone:        " โซน B ",
		ProductType: " ผัก ",
		OwnerName:   " ป้าแดง ",
		Phone:       " 0812345678 ",
		LineID:      " @padaeng ",
	}

	profile, ok := req.clean()
	require.True(t, ok)
	require.Equal(t, domain.ShopProfile{
		ShopName:    "ร้านผักป้าแดง",
		Zone:        "โซน B",
		ProductType: "ผัก",
		OwnerName:   "ป้าแดง",
		Phone:       "0812345678",
		LineID:      "@padaeng",
	}, profile)
}
