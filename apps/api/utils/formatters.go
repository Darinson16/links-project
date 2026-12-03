package utils

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func ConvertParamsIdToInt(id string) (convertedId int, status int, err error) {
	if id == "" {
		log.Println(id)
		return 0, http.StatusBadRequest, fmt.Errorf("This is not a valid id. Try again!")
	}

	convertedId, err = strconv.Atoi(id)
	if err != nil {
		log.Println(err)
		return 0, http.StatusInternalServerError, fmt.Errorf("There was a internal problem. Try again later!")
	}

	return convertedId, http.StatusOK, nil
}
