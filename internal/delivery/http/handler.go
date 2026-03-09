// Package http implements the HTTP delivery layer for the Nephro-Detect API
package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/partayasa/nephro-detect/internal/usecase"
	"github.com/partayasa/nephro-detect/pkg/security"
)

/*
================================================================================
NEPHRO-DETECT API SPECIFICATION
================================================================================

BASE URL: /api/v1

ENDPOINTS:
----------

AUTHENTICATION:
  POST   /auth/login          - Login and receive JWT tokens
  POST   /auth/refresh        - Refresh access token
  POST   /auth/logout         - Logout (invalidate token)

CALCIUM DETECTION:
  POST   /calcium/analyze     - Analyze color coordinate and calculate calcium
  GET    /calcium/:id         - Get test result by ID
  GET    /calcium/patient/:id - Get all results for a patient
  GET    /calcium/pending     - Get pending results

PATIENTS:
  POST   /patients            - Create new patient
  GET    /patients/:id        - Get patient by ID
  GET    /patients/mrn/:mrn   - Get patient by MRN

CALIBRATION:
  GET    /calibration/active  - Get active calibration
  POST   /calibration         - Create new calibration

HEALTH:
  GET    /health              - Health check endpoint

================================================================================
*/

// Response represents a standard API response
type Response struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    int    `json:"code"`
}

// Handler implements HTTP handlers for the API
type Handler struct {
	calciumUsecase usecase.CalciumCalculator
	jwtManager     *security.JWTManager
	encryptionKey  string
}

// NewHandler creates a new HTTP handler
func NewHandler(
	calciumUsecase usecase.CalciumCalculator,
	jwtManager *security.JWTManager,
	encryptionKey string,
) *Handler {
	return &Handler{
		calciumUsecase: calciumUsecase,
		jwtManager:     jwtManager,
		encryptionKey:  encryptionKey,
	}
}

// RegisterRoutes registers all API routes
func (h *Handler) RegisterRoutes(r *mux.Router) {
	api := r.PathPrefix("/api/v1").Subrouter()

	// Public routes
	api.HandleFunc("/health", h.healthCheck).Methods("GET")
	api.HandleFunc("/auth/login", h.login).Methods("POST")

	// Protected routes
	protected := api.PathPrefix("").Subrouter()
	protected.Use(h.authMiddleware)

	// Calcium analysis endpoints
	protected.HandleFunc("/calcium/analyze", h.analyzeCalcium).Methods("POST")
	protected.HandleFunc("/calcium/{id}", h.getTestResult).Methods("GET")
	protected.HandleFunc("/calcium/patient/{patientID}", h.getPatientResults).Methods("GET")
	protected.HandleFunc("/calcium/pending", h.getPendingResults).Methods("GET")

	// Patient endpoints
	protected.HandleFunc("/patients", h.createPatient).Methods("POST")
	protected.HandleFunc("/patients/{id}", h.getPatient).Methods("GET")
	protected.HandleFunc("/patients/mrn/{mrn}", h.getPatientByMRN).Methods("GET")

	// Calibration endpoints
	protected.HandleFunc("/calibration/active", h.getActiveCalibration).Methods("GET")
	protected.HandleFunc("/calibration", h.createCalibration).Methods("POST")
}

// ============================================================================
// MIDDLEWARE
// ============================================================================

// authMiddleware validates JWT tokens
func (h *Handler) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			h.writeError(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Parse Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			h.writeError(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		// Validate token
		claims, err := h.jwtManager.ValidateToken(token)
		if err != nil {
			if errors.Is(err, security.ErrExpiredToken) {
				h.writeError(w, "Token expired", http.StatusUnauthorized)
				return
			}
			h.writeError(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), "claims", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ============================================================================
// HANDLERS
// ============================================================================

// healthCheck returns API health status
func (h *Handler) healthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeResponse(w, http.StatusOK, "API is healthy", map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"version":   "1.0.0",
	})
}

// login handles user authentication
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Validate credentials against database
	// For demo, return sample tokens
	accessToken, err := h.jwtManager.GenerateAccessToken(
		uuid.New().String(),
		"Demo User",
		req.Username,
		"analyst",
	)
	if err != nil {
		h.writeError(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.jwtManager.GenerateRefreshToken(uuid.New().String())
	if err != nil {
		h.writeError(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	h.writeResponse(w, http.StatusOK, "Login successful", map[string]interface{}{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(security.AccessTokenExpiry.Seconds()),
	})
}

// analyzeCalcium handles calcium concentration analysis
func (h *Handler) analyzeCalcium(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("claims").(*security.Claims)
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request
	var req struct {
		PatientID string                  `json:"patient_id"`
		Color     usecase.ColorCoordinate `json:"color"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate patient ID
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		h.writeError(w, "Invalid patient ID", http.StatusBadRequest)
		return
	}

	// Validate color coordinate
	if err := usecase.ValidateColorCoordinate(req.Color); err != nil {
		h.writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Parse requested_by
	requestedBy, err := uuid.Parse(claims.Sub)
	if err != nil {
		h.writeError(w, "Invalid user ID", http.StatusInternalServerError)
		return
	}

	// Calculate calcium concentration
	result, err := h.calciumUsecase.CalculateConcentration(r.Context(), req.Color, patientID, requestedBy)
	if err != nil {
		h.writeError(w, "Failed to calculate concentration: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.writeResponse(w, http.StatusOK, "Analysis completed", result)
}

// getTestResult retrieves a test result by ID
func (h *Handler) getTestResult(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeError(w, "Invalid result ID", http.StatusBadRequest)
		return
	}

	// TODO: Implement repository call
	// result, err := h.testResultRepo.GetByID(r.Context(), id)

	h.writeResponse(w, http.StatusOK, "Result retrieved", map[string]interface{}{
		"id": id.String(),
	})
}

// getPatientResults retrieves all test results for a patient
func (h *Handler) getPatientResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	patientID, err := uuid.Parse(vars["patientID"])
	if err != nil {
		h.writeError(w, "Invalid patient ID", http.StatusBadRequest)
		return
	}

	// TODO: Implement repository call

	h.writeResponse(w, http.StatusOK, "Results retrieved", map[string]interface{}{
		"patient_id": patientID.String(),
		"results":    []interface{}{},
	})
}

// getPendingResults retrieves pending test results
func (h *Handler) getPendingResults(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement repository call

	h.writeResponse(w, http.StatusOK, "Pending results retrieved", map[string]interface{}{
		"pending": []interface{}{},
	})
}

// createPatient creates a new patient record
func (h *Handler) createPatient(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name             string `json:"patient_name"`
		DateOfBirth      string `json:"date_of_birth"`
		Gender           string `json:"gender"`
		MedicalRecordNum string `json:"medical_record_number"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Implement patient creation with encryption

	h.writeResponse(w, http.StatusCreated, "Patient created", map[string]interface{}{
		"message": "Patient created successfully",
	})
}

// getPatient retrieves a patient by ID
func (h *Handler) getPatient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.writeError(w, "Invalid patient ID", http.StatusBadRequest)
		return
	}

	// TODO: Implement repository call

	h.writeResponse(w, http.StatusOK, "Patient retrieved", map[string]interface{}{
		"id": id.String(),
	})
}

// getPatientByMRN retrieves a patient by medical record number
func (h *Handler) getPatientByMRN(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	mrn := vars["mrn"]

	// TODO: Implement repository call

	h.writeResponse(w, http.StatusOK, "Patient retrieved", map[string]interface{}{
		"mrn": mrn,
	})
}

// getActiveCalibration retrieves the active calibration
func (h *Handler) getActiveCalibration(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement repository call

	h.writeResponse(w, http.StatusOK, "Calibration retrieved", map[string]interface{}{
		"calibration": "active",
	})
}

// createCalibration creates a new calibration record
func (h *Handler) createCalibration(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement calibration creation

	h.writeResponse(w, http.StatusCreated, "Calibration created", map[string]interface{}{
		"message": "Calibration created successfully",
	})
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// writeResponse writes a JSON response
func (h *Handler) writeResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}

	json.NewEncoder(w).Encode(response)
}

// writeError writes an error response
func (h *Handler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Success: false,
		Error:   message,
		Code:    statusCode,
	}

	json.NewEncoder(w).Encode(response)
}

// getUserFromContext extracts user claims from context
func getUserFromContext(ctx context.Context) (*security.Claims, bool) {
	claims, ok := ctx.Value("claims").(*security.Claims)
	return claims, ok
}
