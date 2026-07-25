package entity

type PaymentEntity struct {
	ID         int64  `json:"id"`
	IDUser     int64  `json:"idUser"`
	IDProduto  int64  `json:"idProduto"`
	CardNumber string `json:"cardNumber"`
}
