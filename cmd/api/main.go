package main

import (
	"log"
	"net/http"
	"os"

	"testovoe/config"
	api "testovoe/internal/employee/delivery/http"
	"testovoe/internal/employee/repository"
	"testovoe/internal/employee/usecase"
	postgres "testovoe/pkg/db"
	"testovoe/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	log.Println("Starting api server")

	configPath := config.GetConfigPath(os.Getenv("CONFIG_PATH"))
	cfgFile, err := config.LoadConfig(configPath)

	if err != nil {
		log.Fatalf("LoadConfig: %v", err)
	}

	cfg, err := config.ParseConfig(cfgFile)
	if err != nil {
		log.Fatalf("ParseConfig: %v", err)
	}

	appLogger := logger.NewApiLogger()
	appLogger.Sync()

	psqlDB, err := postgres.NewPsqlDB(cfg)
	if err != nil {
		appLogger.Fatal("Postgresql init: %s", zap.Error(err))
	} else {
		appLogger.Info("Postgres connected, Status: %#v")
	}

	repo := repository.NewPostgresRepository(psqlDB)
	uc := usecase.NewDepartmentUseCase(repo)
	h := api.NewHandlers(uc)

	router := api.NewRouter(h)

	server := &http.Server{
		Addr:    cfg.Server.Port,
		Handler: router,
	}

	appLogger.Info("Starting API server on port " + cfg.Server.Port)
	if err := server.ListenAndServe(); err != nil {
		appLogger.Fatal("Server failed: %v", zap.Error(err))
	}

}
