package repositories

import (
	entity "payment-service/domain/entities"
)

type Payment interface {
	Pay(payment entity.PaymentEntity) error
}
