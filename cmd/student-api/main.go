package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/utkarshm15/student-api/internal/config"
	"github.com/utkarshm15/student-api/internal/http/handlers/student"
)

func main() {
	cfg := config.MustLoad()

	router := http.NewServeMux()

	router.HandleFunc("POST /api/students",student.New())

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