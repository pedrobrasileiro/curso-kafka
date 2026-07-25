package main

import (
	"go.uber.org/fx"

	domainRepositories "payment-service/domain/repositories"
	"payment-service/domain/usecases"
	infraDatasources "payment-service/infra/datasources"
	infraRepositories "payment-service/infra/repositories"
	"payment-service/internal/config"
	"payment-service/internal/router"
	"payment-service/presentation/rest"
)

func main() {
	fx.New(
		fx.Provide(
			config.Load,
			provideBrokers,
			provideTopic,
			providePartitions,
			provideProducer,
			providePinger,
			fx.Annotate(
				infraDatasources.NewKafkaPaymentDatasource,
				fx.As(new(infraDatasources.PaymentDatasource)),
			),
			fx.Annotate(
				infraRepositories.NewPaymentRepository,
				fx.As(new(domainRepositories.Payment)),
			),
			usecases.NewPayUsecase,
			rest.NewPaymentHandler,
			router.New,
		),
		fx.Invoke(registerHTTPServer),
	).Run()
}
