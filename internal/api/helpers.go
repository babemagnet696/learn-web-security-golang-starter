package api

import (
	"github.com/bootdotdev/learn-web-security/internal/orders"
	"github.com/bootdotdev/learn-web-security/internal/storefront"
)

func productToProductResponse(product storefront.Product) productResponse {
	return productResponse{
		ID: product.ID,
		Name: product.Name,
		Description: product.Description,
		ImagePath: product.ImagePath,
		PriceCents: product.CostCents,
	}
}

func orderToOrderResponse(order orders.Order) orderResponse {
	return orderResponse{
		ID:          order.ID,
		Status:      order.Status,
    	TotalCents: order.TotalCents,
    	CreatedAt:  order.CreatedAt,
	}
}