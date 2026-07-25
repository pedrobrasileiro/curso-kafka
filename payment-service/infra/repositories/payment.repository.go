package repositories

import (
	entity "payment-service/domain/entities"
	"payment-service/infra/datasources"
)

type PaymentRepository struct {
	datasource datasources.PaymentDatasource
}

func NewPaymentRepository(datasource datasources.PaymentDatasource) *PaymentRepository {
	return &PaymentRepository{datasource: datasource}
}

func (r *PaymentRepository) Pay(payment entity.PaymentEntity) error {
	return r.datasource.Publish(payment)
}
