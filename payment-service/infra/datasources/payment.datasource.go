package datasources

import (
	entity "payment-service/domain/entities"
)

type PaymentDatasource interface {
	Publish(payment entity.PaymentEntity) error
}
