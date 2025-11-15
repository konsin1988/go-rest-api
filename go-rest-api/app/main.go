package main

import (
    "net/http"
    "log"

    "konsin1988/go-rest-api/config"
    "konsin1988/go-rest-api/handlers"
    "konsin1988/go-rest-api/repositories"
)

func main() {
    config.ConnectDB()
    defer config.DB.Close()

    revenueRepo := repositories.NewRevenueRepository(config.DB)
    revenueHandler := handlers.NewRevenueHandler(revenueRepo) 

    http.HandleFunc("/health", revenueHandler.Health)
    http.HandleFunc("/api/plan/", revenueHandler.GetPlan)
    http.HandleFunc("/api/frc/list/", revenueHandler.GetListFrc)
    http.HandleFunc("/api/fact/", revenueHandler.GetFact)
    http.HandleFunc("/api/frc/by_user/", revenueHandler.GetFrcByUser)
    http.HandleFunc("/api/est/", revenueHandler.GetEstByFrc)
    http.HandleFunc("/api/est/save/", revenueHandler.UpdateEst)

    log.Println("Server started on :8080")
    log.Fatal(http.ListenAndServe(":8000", nil))
}

