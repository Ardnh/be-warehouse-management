package dto

import (
	"testing"

	"github.com/Ardnh/be-warehouse-management/internal/domain/entity"
)

func TestToReceivingItemResponseCalculatesRemainingQuantity(t *testing.T) {
	item := &entity.ReceivingItem{
		ReceivedQty: 10,
		InboundOrderItem: &entity.InboundOrderItem{
			ExpectedQty: 100,
			ReceivingItems: []entity.ReceivingItem{
				{ReceivedQty: 10, Receiving: &entity.Receiving{Status: "partial"}},
				{ReceivedQty: 20, Receiving: &entity.Receiving{Status: "completed"}},
				{ReceivedQty: 30, Receiving: &entity.Receiving{Status: "cancelled"}},
			},
		},
	}

	response := ToReceivingItemResponse(item)
	if response.ExpectedQty != 100 {
		t.Errorf("expected_qty = %d, want 100", response.ExpectedQty)
	}
	if response.RemainingQty != 70 {
		t.Errorf("remaining_qty = %d, want 70", response.RemainingQty)
	}
}

func TestToReceivingItemResponseClampsRemainingQuantityAtZero(t *testing.T) {
	item := &entity.ReceivingItem{
		InboundOrderItem: &entity.InboundOrderItem{
			ExpectedQty: 100,
			ReceivingItems: []entity.ReceivingItem{
				{ReceivedQty: 120, Receiving: &entity.Receiving{Status: "completed"}},
			},
		},
	}

	response := ToReceivingItemResponse(item)
	if response.RemainingQty != 0 {
		t.Errorf("remaining_qty = %d, want 0", response.RemainingQty)
	}
}
