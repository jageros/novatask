package apt

import (
	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/aptos-labs/aptos-go-sdk/crypto"
	"github.com/zeromicro/go-zero/core/threading"
	"nova_task/internal/svc"
)

type Apt struct {
	svcCtx svc.ServiceContext
	client *aptos.Client
	sender *aptos.Account

	payloads chan aptos.TransactionBuildPayload
	results  chan aptos.TransactionSubmissionResponse

	isTest bool
}

func NewApt(svcCtx svc.ServiceContext, privateKeyStr string, isTest bool) (*Apt, error) {
	var networkConfig aptos.NetworkConfig
	if isTest {
		networkConfig = aptos.TestnetConfig
	} else {
		networkConfig = aptos.MainnetConfig
	}
	client, err := aptos.NewClient(networkConfig)
	if err != nil {
		return nil, err
	}

	privateKey := &crypto.Ed25519PrivateKey{}
	err = privateKey.FromHex(privateKeyStr)
	if err != nil {
		return nil, err
	}

	sender, err := aptos.NewAccountFromSigner(privateKey)
	if err != nil {
		return nil, err
	}

	payloads := make(chan aptos.TransactionBuildPayload, 100)
	results := make(chan aptos.TransactionSubmissionResponse, 100)

	threading.GoSafe(func() {
		client.BuildSignAndSubmitTransactions(sender, payloads, results)
	})

	a := &Apt{
		client:   client,
		sender:   sender,
		payloads: payloads,
		results:  results,
		isTest:   isTest,
	}

	threading.GoSafe(func() {
		for result := range results {
			a.handleResult(result)
		}
	})

	return a, nil
}

func (a *Apt) transferUsdt(id uint64, toAddress string, amount uint64) error {
	receiver := aptos.AccountAddress{}
	err := receiver.ParseStringRelaxed(toAddress)
	if err != nil {
		return err
	}

	// 0x1::primary_fungible_store::transfer
	// fungible_asset::Metadata
	contractAddress := aptos.AccountAddress{}
	err = receiver.ParseStringRelaxed("0x43417434fd869edee76cca2a4d2301e528a1551b1d719b75c350c3c97d15b8b9")
	if err != nil {
		return err
	}
	coinType := &aptos.TypeTag{
		Value: &aptos.StructTag{
			Address:    contractAddress,
			Module:     "coin",
			Name:       "USDT",
			TypeParams: []aptos.TypeTag{}, // USDT 没有额外的类型参数
		},
	}

	p, err := aptos.CoinTransferPayload(coinType, receiver, amount)
	if err != nil {
		return err
	}

	a.payloads <- aptos.TransactionBuildPayload{
		Id:    id,
		Type:  aptos.TransactionSubmissionTypeSingle,
		Inner: aptos.TransactionPayload{Payload: p},
	}
	return nil
}

func (a *Apt) handleResult(result aptos.TransactionSubmissionResponse) {

}

func (a *Apt) Start() {
	a.svcCtx.

}

func (a *Apt) Stop() {
	close(a.payloads)
	close(a.results)
}
