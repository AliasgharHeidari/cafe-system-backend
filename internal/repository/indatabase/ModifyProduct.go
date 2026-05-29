package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
	"log"
)

func ModifyProduct(productID int, updates map[string]interface{}) error {

	db := postgres.GetDB()

	res := db.Model(&model.Product{}).Where("id = ?", productID).Updates(updates)
	if res.Error != nil {
		log.Println(res.Error)
		return InternalErr
	}

	if res.RowsAffected == 0 {
		log.Println("not found")
		return NotFoundErr
	}

	return nil

}
