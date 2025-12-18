package coinservices

import (
	"context"
	"log"
	"time"
)

func StartGeneratingBlocks(ctx context.Context, interval time.Duration, btcClient *BtcClient, ethClient *EthClient, mfdService MfdService) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("block generator started")

	for {
		select {
		case <-ctx.Done():
			log.Println("block generator stopped")
			return
		case <-ticker.C:
			if err := GenerateBlocks(ctx, btcClient, ethClient, mfdService); err != nil {
				log.Printf("Error generating blocks: %v", err)
			}
		}
	}
}

func GenerateBlocks(ctx context.Context, btcClient *BtcClient, ethClient *EthClient, mfdService MfdService) error {
	err := btcClient.GenerateBlocks(101)
	if err != nil {
		return err
	}

	err = ethClient.GenerateBlocks(ctx, 12)
	if err != nil {
		return err
	}

	return mfdService.CreateBlock(ctx)
}
