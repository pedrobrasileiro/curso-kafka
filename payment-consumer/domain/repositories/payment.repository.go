package repositories

import (
	entity "payment-consumer/domain/entities"
)

type Payment interface {
	Receive(payment entity.PaymentEntity) error
}
