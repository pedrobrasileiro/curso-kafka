package main

import (
	"go.uber.org/fx"

	domainRepositories "payment-consumer/domain/repositories"
	"payment-consumer/domain/usecases"
	infraDatasources "payment-consumer/infra/datasources"
	infraRepositories "payment-consumer/infra/repositories"
	"payment-consumer/internal/config"
)

func main() {
	fx.New(
		fx.Provide(
			config.Load,
			provideBrokers,
			fx.Annotate(
				provideTopic,
				fx.ResultTags(`name:"topic"`),
			),
			fx.Annotate(
				provideGroupID,
				fx.ResultTags(`name:"groupID"`),
			),
			fx.Annotate(
				provideEmailGroupID,
				fx.ResultTags(`name:"emailGroupID"`),
			),
			fx.Annotate(
				provideConsumer,
				fx.ResultTags(`name:"paymentConsumer"`),
			),
			fx.Annotate(
				provideEmailConsumer,
				fx.ResultTags(`name:"emailConsumer"`),
			),
			fx.Annotate(
				infraDatasources.NewConsolePaymentDatasource,
				fx.As(new(infraDatasources.PaymentDatasource)),
			),
			fx.Annotate(
				infraRepositories.NewPaymentRepository,
				fx.As(new(domainRepositories.Payment)),
			),
			usecases.NewReceivePaymentUsecase,
		),
		fx.Invoke(registerConsumer),
	).Run()
}
