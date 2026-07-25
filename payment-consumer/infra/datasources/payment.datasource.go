package datasources

import (
	entity "payment-consumer/domain/entities"
)

type PaymentDatasource interface {
	Print(payment entity.PaymentEntity) error
}
