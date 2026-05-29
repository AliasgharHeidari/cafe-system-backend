package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
	"log"
	"strconv"
)

func ModifyProduct(productID string, input model.UpdateProductRequest) error {
	intProductID, err := strconv.Atoi(productID)
	if err != nil {
		log.Println(err)
	}

	updates := map[string]interface{}{}

	if input.Title != nil {
		updates["title"] = *input.Title
	}
	if input.Price != nil {
		updates["price"] = *input.Price
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.ImageLink != nil {
		updates["imageLink"] = *input.ImageLink
	}

	err = indatabase.ModifyProduct(intProductID, updates)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}
	if errors.Is(err, indatabase.NotFoundErr) {
		return NotfoundErr
	}

	return nil
}
