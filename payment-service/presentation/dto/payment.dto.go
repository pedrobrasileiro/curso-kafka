package dto

import (
	entity "payment-service/domain/entities"
)

type PaymentDTO struct {
	ID         int64  `json:"id"`
	IDUser     int64  `json:"idUser"`
	IDProduto  int64  `json:"idProduto"`
	CardNumber string `json:"cardNumber"`
}

func (d PaymentDTO) ToEntity() entity.PaymentEntity {
	return entity.PaymentEntity{
		ID:         d.ID,
		IDUser:     d.IDUser,
		IDProduto:  d.IDProduto,
		CardNumber: d.CardNumber,
	}
}
