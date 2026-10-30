package midtrans

import (
	midtranssdk "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type Client struct {
	serverKey string
	env       midtranssdk.EnvironmentType
}

func New(serverKey string, env string) *Client {
	environment := midtranssdk.Sandbox
	if env == "production" {
		environment = midtranssdk.Production
	}

	return &Client{
		serverKey: serverKey,
		env:       environment,
	}
}

type ItemDetail struct {
	ID       string
	Name     string
	Price    int64
	Quantity int
}

func (c *Client) CreateTransaction(orderID string, amount int64, items []ItemDetail) (token string, redirectURL string, err error) {
	snapClient := snap.Client{}
	snapClient.New(c.serverKey, c.env)

	itemDetails := make([]midtranssdk.ItemDetails, 0, len(items))
	for _, item := range items {
		itemDetails = append(itemDetails, midtranssdk.ItemDetails{
			ID:    item.ID,
			Name:  item.Name,
			Price: item.Price,
			Qty:   int32(item.Quantity),
		})
	}

	snapReq := &snap.Request{
		TransactionDetails: midtranssdk.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: amount,
		},
		Items: &itemDetails,
	}

	snapResp, midtransErr := snapClient.CreateTransaction(snapReq)
	if midtransErr != nil {
		return "", "", midtransErr
	}

	return snapResp.Token, snapResp.RedirectURL, nil
}
