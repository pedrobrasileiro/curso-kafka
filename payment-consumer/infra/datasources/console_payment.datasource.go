package datasources

import (
	"fmt"

	entity "payment-consumer/domain/entities"
)

type ConsolePaymentDatasource struct{}

func NewConsolePaymentDatasource() *ConsolePaymentDatasource {
	return &ConsolePaymentDatasource{}
}

func (d *ConsolePaymentDatasource) Print(payment entity.PaymentEntity) error {
	fmt.Printf("ConsolePaymentDatasource ::: payment recebido %+v\n", payment)
	return nil
}
