package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
	"log"
	"strconv"
)

func DeleteProduct(strInput string) error {

	db := postgres.GetDB()
	input, err := strconv.Atoi(strInput)
	if err != nil {
		log.Println("could not convert string to int")
	}

	res := db.Where("id = ?", input).Delete(&model.Product{})
	if res.Error != nil {
		return InternalErr
	}
	if res.RowsAffected == 0 {
		return NotFoundErr
	}
	return nil
}
