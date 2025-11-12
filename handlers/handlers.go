package handlers

import (
	"CRMSystem/pkg/postgres"
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
)

var db *pgxpool.Pool
var ctx context.Context

func InitHandlers(database *pgxpool.Pool, context context.Context) {
	db = database
	ctx = context
}

func GetCustomer(w http.ResponseWriter, r *http.Request) {
	var params struct {
		APIKey string `json:"api_key"`
		Column string `json:"column"`
		Value  string `json:"value"`
	}
	if user, err := postgres.GetUserByAPIKey(ctx, db, params.APIKey); err != nil || user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	customer, err := postgres.GetCustomerByColumn(ctx, db, params.Column, params.Value)
	if err != nil {
		http.Error(w, "Error getting customer", http.StatusInternalServerError)
		return
	}
	response, err := json.Marshal(customer)
	if err != nil {
		http.Error(w, "Error processing customer data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func InsertCustomer(w http.ResponseWriter, r *http.Request) {
	var params struct {
		APIKey string `json:"api_key"`
		Name   string `json:"name"`
		Phone  string `json:"phone"`
		Email  string `json:"email"`
		Notes  string `json:"notes"`
	}
	if user, err := postgres.GetUserByAPIKey(ctx, db, params.APIKey); err != nil || user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	customer, err := postgres.InsertCustomer(ctx, db, params.Name, params.Phone, params.Email, params.Notes)
	if err != nil {
		http.Error(w, "Error inserting customer", http.StatusInternalServerError)
		return
	}
	response, err := json.Marshal(customer)
	if err != nil {
		http.Error(w, "Error processing customer data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(response)
}

func UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	var params struct {
		APIKey string `json:"api_key"`
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Phone  string `json:"phone"`
		Email  string `json:"email"`
		Notes  string `json:"notes"`
	}
	if user, err := postgres.GetUserByAPIKey(ctx, db, params.APIKey); err != nil || user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	customer, err := postgres.ChangeCustomerParams(ctx, db, params.ID, params.Name, params.Phone, params.Email, params.Notes)
	if err != nil {
		http.Error(w, "Error updating customer", http.StatusInternalServerError)
		return
	}
	response, err := json.Marshal(customer)
	if err != nil {
		http.Error(w, "Error processing customer data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	var params struct {
		APIKey string `json:"api_key"`
		ID     int    `json:"id"`
	}
	if user, err := postgres.GetUserByAPIKey(ctx, db, params.APIKey); err != nil || user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := postgres.DeleteCustomer(ctx, db, params.ID); err != nil {
		http.Error(w, "Error deleting customer", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
