package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct{
	Status string `json:"status"`
	Error string `json:"error"`
}

const (
	StatusOK = "OK" 
	StatusError = "Error"
)

func WriteJson(w http.ResponseWriter,status int,data interface{}) error {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func GenericError(err error) Response{
	return Response{
		Status: StatusError,
		Error: err.Error(),
	} 
}

func ValidationErrors(errs validator.ValidationErrors) Response{
	
	var validErrs []string
	
	for _, err := range errs{
		switch err.ActualTag(){
		case "required" :
			validErrs = append(validErrs, fmt.Sprintf("%s is a required field",err.Field()))
		default :
			validErrs = append(validErrs, fmt.Sprintf("%s is invalid",err.Field()))
		}
	} 
	
	return Response{
		Status: StatusError,
		Error: strings.Join(validErrs,", "),
	} 
}