// sending_concurrent_transactions shows how to submit transactions serially or concurrently on a single account
package main

import (
	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/aptos-labs/aptos-go-sdk/crypto"
)

func setup(networkConfig aptos.NetworkConfig, privateKeyStr string) (*aptos.Client, aptos.TransactionSigner) {
	client, err := aptos.NewClient(networkConfig)
	if err != nil {
		panic("Failed to create client:" + err.Error())
	}

	privateKey := &crypto.Ed25519PrivateKey{}
	err = privateKey.FromHex(privateKeyStr)
	if err != nil {
		panic("Failed to parse private key:" + err.Error())
	}

	sender, err := aptos.NewAccountFromSigner(privateKey)
	if err != nil {
		panic("Failed to create sender:" + err.Error())
	}

	return client, sender
}

func payload(address string, amount uint64) aptos.TransactionPayload {
	receiver := aptos.AccountAddress{}
	err := receiver.ParseStringRelaxed(address)
	if err != nil {
		panic("Failed to parse address:" + err.Error())
	}

	p, err := aptos.CoinTransferPayload(nil, receiver, amount)
	if err != nil {
		panic("Failed to serialize arguments:" + err.Error())
	}
	return aptos.TransactionPayload{Payload: p}
}

type Tx struct {
}

func main() {
	privateKey := "0xd5ff131abc602f96192d3d23531cf1577394f4997f4bffeb249fe605be688ad0"
	client, sender := setup(aptos.DevnetConfig, privateKey)
	// start submission goroutine
	payloads := make(chan aptos.TransactionBuildPayload, 50)
	results := make(chan aptos.TransactionSubmissionResponse, 50)
	go client.BuildSignAndSubmitTransactions(sender, payloads, results)

	// Submit transactions to goroutine
	go func() {
		for i := uint64(0); i < numTransactions; i++ {
			payloads <- aptos.TransactionBuildPayload{
				Id:    i,
				Type:  aptos.TransactionSubmissionTypeSingle,
				Inner: payload("0x1", 1),
			}
		}
		close(payloads)
	}()

	// Wait for all transactions to be processed
	for result := range results {
		if result.Err != nil {
			panic("Failed to submit and wait for transaction:" + result.Err.Error())
		}
	}
}
