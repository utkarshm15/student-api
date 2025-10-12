package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/utkarshm15/student-api/internal/storage"
	"github.com/utkarshm15/student-api/internal/types"
	"github.com/utkarshm15/student-api/internal/utils/response"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var student types.Student
		slog.Info("Creating a student")
		
		err :=json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err,io.EOF) {
			response.WriteJson(w,http.StatusBadRequest,response.GenericError(fmt.Errorf("empty body")))
			return
		}

		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GenericError(err))
			return 
		}

		if err:=validator.New().Struct(student); err!=nil{
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w,http.StatusBadRequest,response.ValidationErrors(validateErrs))
			return 
		}
		lastId ,err := storage.CreateStudent(student.Name,student.Email,student.Age)

		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GenericError(err))
			return 
		}

		response.WriteJson(w,http.StatusCreated, map[string]int64{"studentId" : lastId})
	}
}

func Get(storage storage.Storage) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		id,err:= strconv.ParseInt(r.PathValue("id"),10,64) 

		if(err!=nil){
			response.WriteJson(w,http.StatusBadRequest,response.GenericError((err)))
			return 
		}

		student,err:=storage.GetStudent(id)

		if(err!=nil){
			response.WriteJson(w,http.StatusBadRequest,response.GenericError((err)))
			return 
		}

		response.WriteJson(w,http.StatusAccepted,student)
	}
}

func Delete(storage storage.Storage) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		id,err := strconv.ParseInt(r.PathValue("id"),10,64)
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GenericError(fmt.Errorf("invalid id")))
			return 
		}
		err = storage.DeleteStudent(id)
		if err!=nil{
			response.WriteJson(w,http.StatusInternalServerError,response.GenericError(err))
			return 
		}
		response.WriteJson(w,http.StatusAccepted,map[string]string{"message":"student deleted successfully"})
	}
}

func GetAll(storage storage.Storage) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		students,err := storage.GetAllStudent()

		if err!=nil{
			response.WriteJson(w,http.StatusInternalServerError,response.GenericError(err))
			return 
		}

		response.WriteJson(w,http.StatusOK,students)
	}
}