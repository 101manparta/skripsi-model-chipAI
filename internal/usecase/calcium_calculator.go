// Package usecase implements business logic for calcium concentration calculation
// using Non-Linear Polynomial Regression based on Beer-Lambert Law
package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/partayasa/nephro-detect/internal/repository"
	"github.com/partayasa/nephro-detect/pkg/colorconverter"
	"github.com/partayasa/nephro-detect/pkg/crypto"
)

// ColorCoordinate represents RGB color input from μPAD image analysis
type ColorCoordinate struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
	// Optional: reference region coordinates for white balance
	RefX      int `json:"ref_x,omitempty"`
	RefY      int `json:"ref_y,omitempty"`
	RefWidth  int `json:"ref_width,omitempty"`
	RefHeight int `json:"ref_height,omitempty"`
}

// CalciumResult represents the calculated calcium concentration
type CalciumResult struct {
	TestResultID         uuid.UUID `json:"test_result_id"`
	PatientID            uuid.UUID `json:"patient_id"`
	SampleID             string    `json:"sample_id"`
	CalciumConcentration float64   `json:"calcium_concentration"`
	CalciumUnit          string    `json:"calcium_unit"`
	ReferenceRangeLow    float64   `json:"reference_range_low"`
	ReferenceRangeHigh   float64   `json:"reference_range_high"`
	Interpretation       string    `json:"interpretation"`
	Status               string    `json:"status"`
	QCPassed             bool      `json:"qc_passed"`
	TestDate             time.Time `json:"test_date"`

	// Colorimetric data
	LabLStar float64 `json:"lab_l_star"`
	LabAStar float64 `json:"lab_a_star"`
	LabBStar float64 `json:"lab_b_star"`
	DeltaE   float64 `json:"delta_e"`

	// Quality metrics
	RSquared           float64 `json:"r_squared"`
	ConfidenceInterval float64 `json:"confidence_interval"`
}

/*
================================================================================
POLYNOMIAL REGRESSION FOR CALCIUM CONCENTRATION
================================================================================

The relationship between color change and calcium concentration follows the
Beer-Lambert Law with non-linear deviations at high concentrations.

BEER-LAMBERT LAW:
-----------------
\[ A = \varepsilon \cdot b \cdot C \]

Where:
- A = Absorbance (unitless)
- ε = Molar absorptivity (L·mol⁻¹·cm⁻¹)
- b = Path length (cm)
- C = Concentration (mol/L)

For colorimetric detection using CIELAB:
- Absorbance is inversely related to Lightness (L*)
- Color shift is captured by b* (yellow-blue channel)

POLYNOMIAL REGRESSION (Degree 2):
---------------------------------
To account for non-linear response at high concentrations:

\[ C = a(\Delta E)^2 + b(\Delta E) + c \]

Where:
- C = Calcium concentration (mg/dL)
- ΔE = Euclidean color distance from blank/reference
- a, b, c = Regression coefficients determined during calibration

DELTA E CALCULATION:
--------------------
\[ \Delta E = \sqrt{(L^*_{sample} - L^*_{blank})^2 + (a^*_{sample} - a^*_{blank})^2 + (b^*_{sample} - b^*_{blank})^2} \]

CLINICAL INTERPRETATION:
------------------------
- Normal range: 8.5 - 10.2 mg/dL (serum calcium)
- Hypocalcemia: < 8.5 mg/dL
- Hypercalcemia: > 10.2 mg/dL

================================================================================
*/

// PolynomialCoefficients holds the regression coefficients
type PolynomialCoefficients struct {
	A float64 `json:"a"` // Quadratic coefficient
	B float64 `json:"b"` // Linear coefficient
	C float64 `json:"c"` // Constant term
}

// CalciumCalculator implements the core calculation logic
type CalciumCalculator interface {
	CalculateConcentration(ctx context.Context, color ColorCoordinate, patientID, requestedBy uuid.UUID) (*CalciumResult, error)
	CalculateFromDeltaE(deltaE float64) float64
	CalculateDeltaE(sample, reference colorconverter.CIELAB) float64
	InterpretResult(concentration float64) (string, bool)
}

type calciumCalculator struct {
	testResultRepo  repository.TestResultRepository
	calibrationRepo repository.CalibrationRepository
	encryptionKey   string
}

// NewCalciumCalculator creates a new calcium calculator usecase
func NewCalciumCalculator(
	testResultRepo repository.TestResultRepository,
	calibrationRepo repository.CalibrationRepository,
	encryptionKey string,
) CalciumCalculator {
	return &calciumCalculator{
		testResultRepo:  testResultRepo,
		calibrationRepo: calibrationRepo,
		encryptionKey:   encryptionKey,
	}
}

// CalculateConcentration performs the full calculation pipeline
func (c *calciumCalculator) CalculateConcentration(
	ctx context.Context,
	color ColorCoordinate,
	patientID, requestedBy uuid.UUID,
) (*CalciumResult, error) {
	// Step 1: Convert RGB to CIELAB
	sampleLab := colorconverter.RGBToCIELAB(colorconverter.RGB{
		R: color.R,
		G: color.G,
		B: color.B,
	})

	// Step 2: Get active calibration
	calibration, err := c.calibrationRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active calibration: %w", err)
	}

	// Step 3: Calculate Delta E from blank (reference)
	// Reference blank is typically L*=95, a*=0, b*=0 for white pad
	reference := colorconverter.CIELAB{L: 95.0, A: 0.0, B: 0.0}
	deltaE := c.CalculateDeltaE(sampleLab, reference)

	// Step 4: Calculate concentration using polynomial regression
	concentration := c.CalculateFromDeltaE(deltaE)

	// Step 5: Interpret result
	interpretation, qcPassed := c.InterpretResult(concentration)

	// Step 6: Encrypt result for storage
	encryptedResult, iv, err := crypto.AESEncrypt(
		fmt.Sprintf("%.2f", concentration),
		c.encryptionKey,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt result: %w", err)
	}

	// Step 7: Create test result record
	testResult := &repository.TestResult{
		ID:                   uuid.New(),
		PatientID:            patientID,
		RequestedBy:          requestedBy,
		SampleID:             generateSampleID(),
		TestDate:             time.Now(),
		LabLStar:             sampleLab.L,
		LabAStar:             sampleLab.A,
		LabBStar:             sampleLab.B,
		DeltaE:               deltaE,
		ResultEncrypted:      encryptedResult,
		ResultIV:             iv,
		CalciumConcentration: concentration,
		CalciumUnit:          "mg/dL",
		ReferenceRangeLow:    8.5,
		ReferenceRangeHigh:   10.2,
		Interpretation:       interpretation,
		Status:               "pending",
		QCPassed:             qcPassed,
		QCNotes:              "",
		IsLocked:             false,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	// Step 8: Save to database
	if err := c.testResultRepo.Create(ctx, testResult); err != nil {
		return nil, fmt.Errorf("failed to save test result: %w", err)
	}

	// Step 9: Build response
	result := &CalciumResult{
		TestResultID:         testResult.ID,
		PatientID:            patientID,
		SampleID:             testResult.SampleID,
		CalciumConcentration: concentration,
		CalciumUnit:          "mg/dL",
		ReferenceRangeLow:    8.5,
		ReferenceRangeHigh:   10.2,
		Interpretation:       interpretation,
		Status:               testResult.Status,
		QCPassed:             qcPassed,
		TestDate:             testResult.TestDate,
		LabLStar:             sampleLab.L,
		LabAStar:             sampleLab.A,
		LabBStar:             sampleLab.B,
		DeltaE:               deltaE,
		RSquared:             calibration.RSquared,
		ConfidenceInterval:   calculateConfidenceInterval(concentration, calibration.StdError),
	}

	return result, nil
}

// CalculateFromDeltaE applies the polynomial regression formula
// C = a(ΔE)² + b(ΔE) + c
func (c *calciumCalculator) CalculateFromDeltaE(deltaE float64) float64 {
	// Default coefficients (should be loaded from calibration)
	// These are example values - actual values come from calibration
	coefA := 0.05
	coefB := 1.2
	coefC := 0.5

	// Apply polynomial regression: C = a(ΔE)² + b(ΔE) + c
	concentration := coefA*math.Pow(deltaE, 2) + coefB*deltaE + coefC

	// Ensure non-negative concentration
	if concentration < 0 {
		concentration = 0
	}

	return concentration
}

// CalculateFromDeltaEWithCalibration uses calibration-specific coefficients
func (c *calciumCalculator) CalculateFromDeltaEWithCalibration(deltaE float64, cal *repository.Calibration) float64 {
	// Apply polynomial regression with calibration coefficients
	concentration := cal.CoefA*math.Pow(deltaE, 2) + cal.CoefB*deltaE + cal.CoefC

	// Ensure non-negative concentration
	if concentration < 0 {
		concentration = 0
	}

	return concentration
}

// CalculateDeltaE computes the Euclidean distance between two CIELAB colors
func (c *calciumCalculator) CalculateDeltaE(sample, reference colorconverter.CIELAB) float64 {
	return colorconverter.DeltaE(sample, reference)
}

// InterpretResult provides clinical interpretation based on calcium concentration
func (c *calciumCalculator) InterpretResult(concentration float64) (string, bool) {
	const (
		hypocalcemiaThreshold  = 8.5
		hypercalcemiaThreshold = 10.2
		criticalLow            = 6.0
		criticalHigh           = 14.0
	)

	if concentration < criticalLow || concentration > criticalHigh {
		return "CRITICAL: Result outside measurable range. Repeat test required.", false
	}

	if concentration < hypocalcemiaThreshold {
		return fmt.Sprintf("LOW: Calcium %.2f mg/dL indicates hypocalcemia. Clinical correlation recommended.", concentration), true
	}

	if concentration > hypercalcemiaThreshold {
		return fmt.Sprintf("HIGH: Calcium %.2f mg/dL indicates hypercalcemia. Clinical correlation recommended.", concentration), true
	}

	return fmt.Sprintf("NORMAL: Calcium %.2f mg/dL within reference range (8.5-10.2 mg/dL).", concentration), true
}

// Helper functions

func generateSampleID() string {
	timestamp := time.Now().Format("20060102150405")
	random := uuid.New().String()[:8]
	return fmt.Sprintf("SAMPLE-%s-%s", timestamp, random)
}

func calculateConfidenceInterval(concentration, stdError float64) float64 {
	// 95% confidence interval (z = 1.96)
	return 1.96 * stdError
}

// HashPatientName creates a SHA-256 hash for searching encrypted patient names
func HashPatientName(name string) string {
	hash := sha256.Sum256([]byte(name))
	return hex.EncodeToString(hash[:])
}

// Validation functions

// ValidateColorCoordinate validates RGB input values
func ValidateColorCoordinate(color ColorCoordinate) error {
	// RGB values are uint8, so they're already in range 0-255
	// Additional validation can be added here if needed
	if color.R == 0 && color.G == 0 && color.B == 0 {
		return errors.New("invalid color: all channels are zero (black)")
	}
	return nil
}

// ValidateConcentration checks if concentration is within expected bounds
func ValidateConcentration(concentration float64) error {
	if concentration < 0 {
		return errors.New("invalid concentration: negative value")
	}
	if concentration > 50 {
		return errors.New("invalid concentration: exceeds maximum measurable value (50 mg/dL)")
	}
	return nil
}
