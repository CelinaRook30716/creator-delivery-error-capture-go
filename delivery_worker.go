package main

import (
	"fmt"
	"strings"
)

type Delivery struct {
	CreatorID string
	AssetID   string
	Stage     string
}

type DeliveryState string

const (
	Delivered DeliveryState = "delivered"
	Captured  DeliveryState = "error-captured"
)

func deliveryDecision(err error) DeliveryState {
	if err == nil {
		return Delivered
	}
	return Captured
}

func captureDeliveryError(client *ErrorsClient, delivery Delivery, err error) error {
	if err == nil {
		return nil
	}
	groupKey := strings.Join([]string{delivery.CreatorID, delivery.AssetID, delivery.Stage}, ":")
	_, captureErr := client.Capture(captureRequest{Exception: map[string]string{
		"type":    fmt.Sprintf("%T", err),
		"message": err.Error(),
		"group":   groupKey,
	}}, groupKey)
	return captureErr
}

func main() {
	client, err := NewErrorsClient()
	if err != nil {
		fmt.Println(err)
		return
	}
	delivery := Delivery{CreatorID: "creator-42", AssetID: "pack-17", Stage: "signed-download"}
	processingErr := fmt.Errorf("asset processing returned no artifact")
	if err := captureDeliveryError(client, delivery, processingErr); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(deliveryDecision(processingErr))
}
