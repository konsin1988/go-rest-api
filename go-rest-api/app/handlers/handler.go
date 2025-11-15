package handlers

import (
    "encoding/json"
    "net/http"

    "konsin1988/go-rest-api/repositories"
    "konsin1988/go-rest-api/models"
)

type RevenueHandler struct {
    Repo *repositories.RevenueRepository
}

func NewRevenueHandler(repo *repositories.RevenueRepository) *RevenueHandler {
    return &RevenueHandler{Repo: repo}
}

//Health
func (h *RevenueHandler) Health(w http.ResponseWriter, r *http.Request) {
    if err := h.Repo.Ping(); err != nil {
	http.Error(w, "database not reachable", http.StatusServiceUnavailable)
	return 
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status": "ok"}`))
}

// Plan
func (h *RevenueHandler) GetPlan(w http.ResponseWriter, r *http.Request) {
    frc := r.URL.Query().Get("frc")
    if frc == "" {
        http.Error(w, "missing frc parameter", http.StatusBadRequest)
        return
    }
    plans, err := h.Repo.GetPlanByFrc(frc)
    if err != nil {
	http.Error(w, "database error", http.StatusInternalServerError)
	return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(plans)
}
// ListFrc
func (h *RevenueHandler) GetListFrc(w http.ResponseWriter, r *http.Request){
    listFrc, err := h.Repo.GetListFrc()
    if err != nil {
	http.Error(w, "database error", http.StatusInternalServerError)
	return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(listFrc)
}

//Fact
func (h *RevenueHandler) GetFact(w http.ResponseWriter, r *http.Request){
    frc := r.URL.Query().Get("frc")
    if frc == "" {
	http.Error(w, "missing frc param", http.StatusBadRequest)
	return
    }
    fact, err := h.Repo.GetFactByFrc(frc)
    if err != nil {
	http.Error(w, "database error", http.StatusInternalServerError)
	return
    }
    result := make(map[int]models.FactStruct)
    for _, p := range fact {
	result[p.MONTH] = p
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

// FrcByUser
func (h *RevenueHandler) GetFrcByUser(w http.ResponseWriter, r *http.Request){
    user := r.URL.Query().Get("user")
    if user == "" {
	http.Error(w, "missing user parameter", http.StatusBadRequest)
	return
    }
    frcList, err := h.Repo.GetFrcByUser(user)
    if err != nil {
	http.Error(w, "database error", http.StatusInternalServerError)
	return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(frcList)
}

//EstimateByFrc
func (h *RevenueHandler) GetEstByFrc(w http.ResponseWriter, r *http.Request){
    frc := r.URL.Query().Get("frc")
    if frc == "" {
	http.Error(w, "missing frc parameter", http.StatusBadRequest)
	return
    }
    estByFrc, err := h.Repo.GetEstByFrc(frc)
    if err != nil {
	http.Error(w, "database error", http.StatusInternalServerError)
	return
    }
    result := make(map[int]models.EstimateStruct)
    for i, p := range estByFrc {
	result[i+1] = p
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

//EstimateUpdater
func (h *RevenueHandler) UpdateEst(w http.ResponseWriter, r *http.Request){
    var req models.EstimateUpdateStruct
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
	http.Error(w, "invalid request", http.StatusBadRequest)
	return
    } 

    err := h.Repo.UpdateEst(req.ID, req.FIELD, req.FIELD_VALUE)
    if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
    }
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status":"updated"}`))
}
