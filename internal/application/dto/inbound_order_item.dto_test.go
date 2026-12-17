package dto

import (
	"testing"

	"github.com/Ardnh/be-warehouse-management/internal/domain/entity"
)

func TestToInboundOrderItemResponseIncludesReceivedAndRemainingQuantities(t *testing.T) {
	item := &entity.InboundOrderItem{
		ExpectedQty: 100,
		ReceivingItems: []entity.ReceivingItem{
			{ReceivedQty: 10, Receiving: &entity.Receiving{Status: "partial"}},
			{ReceivedQty: 20, Receiving: &entity.Receiving{Status: "completed"}},
			{ReceivedQty: 30, Receiving: &entity.Receiving{Status: "cancelled"}},
		},
	}

	response := ToInboundOrderItemResponse(item)
	if response.ReceivedQty != 30 {
		t.Errorf("received_qty = %d, want 30", response.ReceivedQty)
	}
	if response.RemainingQty != 70 {
		t.Errorf("remaining_qty = %d, want 70", response.RemainingQty)
	}
}
