package handler

import (
	"encoding/json"
	"fmt"
	"mlm-system/service"
	"net/http"

	"github.com/gorilla/mux"
)

func RegisterMemberHandler(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID       string `json:"id"`
		ParentID string `json:"parent_id"`
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	err := service.RegisterMember(req.ID, req.ParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Member registered successfully")
}

func MigrateMemberHandler(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID         string `json:"id"`
		NewParentID string `json:"new_parent_id"`
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	err := service.MigrateMember(req.ID, req.NewParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Member migrated successfully")
}

func CalculateBonusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	bonus, err := service.CalculateBonus(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := map[string]interface{}{
		"member_id": id,
		"bonus":     bonus,
	}
	json.NewEncoder(w).Encode(resp)
}
