package repositories

import (
	entity "payment-consumer/domain/entities"
	"payment-consumer/infra/datasources"
)

type PaymentRepository struct {
	datasource datasources.PaymentDatasource
}

func NewPaymentRepository(datasource datasources.PaymentDatasource) *PaymentRepository {
	return &PaymentRepository{datasource: datasource}
}

func (r *PaymentRepository) Receive(payment entity.PaymentEntity) error {
	return r.datasource.Print(payment)
}
