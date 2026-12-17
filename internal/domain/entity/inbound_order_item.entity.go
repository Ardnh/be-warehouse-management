package entity

import (
	"time"

	"github.com/google/uuid"
)

type InboundOrderItem struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	InboundOrderID uuid.UUID `gorm:"type:uuid;not null;index"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null;index"`
	ExpectedQty    int       `gorm:"type:integer;not null;default:0"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`

	InboundOrder   *InboundOrder   `gorm:"foreignKey:InboundOrderID"`
	Product        *Product        `gorm:"foreignKey:ProductID"`
	ReceivingItems []ReceivingItem `gorm:"foreignKey:InboundOrderItemID"`
}

func (InboundOrderItem) TableName() string { return "inbound_order_items" }

func (i *InboundOrderItem) TotalReceivedQty() int {
	if i == nil {
		return 0
	}

	total := 0
	for _, receivingItem := range i.ReceivingItems {
		if receivingItem.Receiving == nil || receivingItem.Receiving.Status != "cancelled" {
			total += receivingItem.ReceivedQty
		}
	}
	return total
}

func (i *InboundOrderItem) RemainingQty() int {
	if i == nil {
		return 0
	}

	remaining := i.ExpectedQty - i.TotalReceivedQty()
	if remaining < 0 {
		return 0
	}
	return remaining
}
