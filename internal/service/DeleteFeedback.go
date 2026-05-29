package service

import (
	"cafe/internal/repository/indatabase"
	"errors"
	"log"
	"strconv"
)

func DeleteFeedback(strInput string) error {
	input, err := strconv.Atoi(strInput)
	if err != nil {
		log.Println("error while string convert, error: ", err)
	}

	err = indatabase.DeleteFeedback(input)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}

	if errors.Is(err, indatabase.NotFoundErr) {
		return NotfoundErr
	}
	return nil
}
