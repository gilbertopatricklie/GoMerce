package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"gomerce/internal/model"
)

func HashCheckoutRequest(req model.CheckoutRequest) (string, error) {
    items := append(
        []model.CheckoutItemRequest(nil),
        req.Items...,
    )

    sort.Slice(items, func(i, j int) bool {
        return items[i].ProductID < items[j].ProductID
    })

    normalizedRequest := model.CheckoutRequest{
        Items: items,
    }

    payload, err := json.Marshal(normalizedRequest)
    if err != nil {
        return "", err
    }

    hash := sha256.Sum256(payload)

    return hex.EncodeToString(hash[:]), nil
}