package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/utkarshm15/student-api/internal/config"
	"github.com/utkarshm15/student-api/internal/http/handlers/student"
	"github.com/utkarshm15/student-api/internal/storage/sqlite"
)

func main() {
	cfg := config.MustLoad()

	storage,err := sqlite.New(cfg)

	if err!=nil{
		log.Fatal(err)
	}

	router := http.NewServeMux()

	router.HandleFunc("POST /api/students",student.New(storage))
	router.HandleFunc("GET /api/students/{id}",student.Get(storage))
	router.HandleFunc("DELETE /api/students/{id}",student.Delete(storage))
	router.HandleFunc("GET /api/students",student.GetAll(storage))

	server := http.Server{
		Addr: cfg.Address,
		Handler: router,
	}

	ch := make(chan os.Signal,1)

	signal.Notify(ch,os.Interrupt,syscall.SIGINT,syscall.SIGTERM)
	
	
	go func(){
		err := server.ListenAndServe()
		
		if err!=nil {
			slog.Error(err.Error())
		}
		}()
		
		<- ch

		slog.Info("Shutting down the server")

		ctx,cancel := context.WithTimeout(context.Background(),5*time.Second)

		defer cancel()

		if err := server.Shutdown(ctx); err !=nil{
			slog.Info("Unable to shutdown server:",slog.String("error",err.Error()))
		}

		slog.Info("Server shutdown successfully")
}