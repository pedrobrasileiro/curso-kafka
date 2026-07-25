package usecases

import (
	entity "payment-consumer/domain/entities"
	"payment-consumer/domain/repositories"
)

type ReceivePaymentUsecase struct {
	repository repositories.Payment
}

func NewReceivePaymentUsecase(repository repositories.Payment) *ReceivePaymentUsecase {
	return &ReceivePaymentUsecase{repository: repository}
}

func (u *ReceivePaymentUsecase) Execute(payment entity.PaymentEntity) error {
	return u.repository.Receive(payment)
}
