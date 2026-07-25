package usecases

import (
	entity "payment-service/domain/entities"
	"payment-service/domain/repositories"
)

type PayUsecase struct {
	repository repositories.Payment
}

func NewPayUsecase(repository repositories.Payment) *PayUsecase {
	return &PayUsecase{repository: repository}
}

func (u *PayUsecase) Execute(payment entity.PaymentEntity) error {
	return u.repository.Pay(payment)
}
