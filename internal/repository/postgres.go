package repository

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Entity models
type Patient struct {
	ID                   uuid.UUID
	PatientNameEncrypted []byte
	PatientNameIV        []byte
	PatientNameHash      string
	DateOfBirth          time.Time
	Gender               string
	MedicalRecordNumber  string
	CreatedBy            uuid.UUID
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type TestResult struct {
	ID                   uuid.UUID
	PatientID            uuid.UUID
	RequestedBy          uuid.UUID
	SampleID             string
	TestDate             time.Time
	LabLStar             float64
	LabAStar             float64
	LabBStar             float64
	DeltaE               float64
	ResultEncrypted      []byte
	ResultIV             []byte
	CalciumConcentration float64
	CalciumUnit          string
	ReferenceRangeLow    float64
	ReferenceRangeHigh   float64
	Interpretation       string
	Status               string
	ValidatedBy          uuid.UUID
	ValidatedAt          time.Time
	QCPassed             bool
	QCNotes              string
	IsLocked             bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type Calibration struct {
	ID                    uuid.UUID
	BatchNumber           string
	ReagentLot            string
	PadType               string
	Temperature           float64
	Humidity              float64
	Illumination          string
	CoefA                 float64
	CoefB                 float64
	CoefC                 float64
	RSquared              float64
	StdError              float64
	LimitOfDetection      float64
	LimitOfQuantification float64
	ValidFrom             time.Time
	ValidUntil            time.Time
	CreatedBy             uuid.UUID
	ApprovedBy            uuid.UUID
	IsActive              bool
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type AuditTrail struct {
	ID           int64
	EventID      uuid.UUID
	Timestamp    time.Time
	UserID       uuid.UUID
	UserAction   string
	TableName    string
	RecordID     uuid.UUID
	OldValues    string
	NewValues    string
	IPAddress    string
	UserAgent    string
	SessionID    string
	PreviousHash string
	CurrentHash  string
	CreatedAt    time.Time
}

// TestResultRepository defines the interface for test result data access
type TestResultRepository interface {
	Create(ctx context.Context, tr *TestResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*TestResult, error)
	GetByPatientID(ctx context.Context, patientID uuid.UUID, limit, offset int) ([]*TestResult, error)
	GetBySampleID(ctx context.Context, sampleID string) (*TestResult, error)
	Update(ctx context.Context, tr *TestResult) error
	Validate(ctx context.Context, id uuid.UUID, validatedBy uuid.UUID) error
	GetPending(ctx context.Context, limit int) ([]*TestResult, error)
}

// PatientRepository defines the interface for patient data access
type PatientRepository interface {
	Create(ctx context.Context, p *Patient) error
	GetByID(ctx context.Context, id uuid.UUID) (*Patient, error)
	GetByMRN(ctx context.Context, mrn string) (*Patient, error)
	GetByNameHash(ctx context.Context, nameHash string) (*Patient, error)
	Update(ctx context.Context, p *Patient) error
}

// CalibrationRepository defines the interface for calibration data access
type CalibrationRepository interface {
	Create(ctx context.Context, c *Calibration) error
	GetActive(ctx context.Context) (*Calibration, error)
	GetByBatchNumber(ctx context.Context, batchNumber string) (*Calibration, error)
	GetValidForDate(ctx context.Context, date time.Time) (*Calibration, error)
}

// postgresTestResultRepo implements TestResultRepository
type postgresTestResultRepo struct {
	db *sql.DB
}

// NewTestResultRepository creates a new PostgreSQL test result repository
func NewTestResultRepository(db *sql.DB) TestResultRepository {
	return &postgresTestResultRepo{db: db}
}

func (r *postgresTestResultRepo) Create(ctx context.Context, tr *TestResult) error {
	query := `
		INSERT INTO test_results (
			id, patient_id, requested_by, sample_id, test_date,
			lab_l_star, lab_a_star, lab_b_star, delta_e,
			result_encrypted, result_iv, calcium_concentration, calcium_unit,
			reference_range_low, reference_range_high, interpretation,
			status, qc_passed, qc_notes, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		tr.ID,
		tr.PatientID,
		nullUUID(tr.RequestedBy),
		tr.SampleID,
		tr.TestDate,
		tr.LabLStar,
		tr.LabAStar,
		tr.LabBStar,
		tr.DeltaE,
		tr.ResultEncrypted,
		tr.ResultIV,
		tr.CalciumConcentration,
		tr.CalciumUnit,
		tr.ReferenceRangeLow,
		tr.ReferenceRangeHigh,
		tr.Interpretation,
		tr.Status,
		tr.QCPassed,
		nullString(tr.QCNotes),
		tr.CreatedAt,
		tr.UpdatedAt,
	)

	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok {
			if pgErr.Code == "23505" { // unique_violation
				return errors.New("sample ID already exists")
			}
		}
		return err
	}

	return nil
}

func (r *postgresTestResultRepo) GetByID(ctx context.Context, id uuid.UUID) (*TestResult, error) {
	query := `
		SELECT 
			id, patient_id, requested_by, sample_id, test_date,
			lab_l_star, lab_a_star, lab_b_star, delta_e,
			result_encrypted, result_iv, calcium_concentration, calcium_unit,
			reference_range_low, reference_range_high, interpretation,
			status, validated_by, validated_at, qc_passed, qc_notes,
			is_locked, created_at, updated_at
		FROM test_results
		WHERE id = $1
	`

	tr := &TestResult{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tr.ID,
		&tr.PatientID,
		&tr.RequestedBy,
		&tr.SampleID,
		&tr.TestDate,
		&tr.LabLStar,
		&tr.LabAStar,
		&tr.LabBStar,
		&tr.DeltaE,
		&tr.ResultEncrypted,
		&tr.ResultIV,
		&tr.CalciumConcentration,
		&tr.CalciumUnit,
		&tr.ReferenceRangeLow,
		&tr.ReferenceRangeHigh,
		&tr.Interpretation,
		&tr.Status,
		&tr.ValidatedBy,
		&tr.ValidatedAt,
		&tr.QCPassed,
		&tr.QCNotes,
		&tr.IsLocked,
		&tr.CreatedAt,
		&tr.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("test result not found")
	}
	if err != nil {
		return nil, err
	}

	return tr, nil
}

func (r *postgresTestResultRepo) GetByPatientID(ctx context.Context, patientID uuid.UUID, limit, offset int) ([]*TestResult, error) {
	query := `
		SELECT 
			id, patient_id, requested_by, sample_id, test_date,
			lab_l_star, lab_a_star, lab_b_star, delta_e,
			result_encrypted, result_iv, calcium_concentration, calcium_unit,
			reference_range_low, reference_range_high, interpretation,
			status, validated_by, validated_at, qc_passed, qc_notes,
			is_locked, created_at, updated_at
		FROM test_results
		WHERE patient_id = $1
		ORDER BY test_date DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, patientID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*TestResult
	for rows.Next() {
		tr := &TestResult{}
		err := rows.Scan(
			&tr.ID,
			&tr.PatientID,
			&tr.RequestedBy,
			&tr.SampleID,
			&tr.TestDate,
			&tr.LabLStar,
			&tr.LabAStar,
			&tr.LabBStar,
			&tr.DeltaE,
			&tr.ResultEncrypted,
			&tr.ResultIV,
			&tr.CalciumConcentration,
			&tr.CalciumUnit,
			&tr.ReferenceRangeLow,
			&tr.ReferenceRangeHigh,
			&tr.Interpretation,
			&tr.Status,
			&tr.ValidatedBy,
			&tr.ValidatedAt,
			&tr.QCPassed,
			&tr.QCNotes,
			&tr.IsLocked,
			&tr.CreatedAt,
			&tr.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, tr)
	}

	return results, rows.Err()
}

func (r *postgresTestResultRepo) GetBySampleID(ctx context.Context, sampleID string) (*TestResult, error) {
	query := `
		SELECT 
			id, patient_id, requested_by, sample_id, test_date,
			lab_l_star, lab_a_star, lab_b_star, delta_e,
			result_encrypted, result_iv, calcium_concentration, calcium_unit,
			reference_range_low, reference_range_high, interpretation,
			status, validated_by, validated_at, qc_passed, qc_notes,
			is_locked, created_at, updated_at
		FROM test_results
		WHERE sample_id = $1
	`

	tr := &TestResult{}
	err := r.db.QueryRowContext(ctx, query, sampleID).Scan(
		&tr.ID,
		&tr.PatientID,
		&tr.RequestedBy,
		&tr.SampleID,
		&tr.TestDate,
		&tr.LabLStar,
		&tr.LabAStar,
		&tr.LabBStar,
		&tr.DeltaE,
		&tr.ResultEncrypted,
		&tr.ResultIV,
		&tr.CalciumConcentration,
		&tr.CalciumUnit,
		&tr.ReferenceRangeLow,
		&tr.ReferenceRangeHigh,
		&tr.Interpretation,
		&tr.Status,
		&tr.ValidatedBy,
		&tr.ValidatedAt,
		&tr.QCPassed,
		&tr.QCNotes,
		&tr.IsLocked,
		&tr.CreatedAt,
		&tr.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("test result not found")
	}
	if err != nil {
		return nil, err
	}

	return tr, nil
}

func (r *postgresTestResultRepo) Update(ctx context.Context, tr *TestResult) error {
	query := `
		UPDATE test_results
		SET 
			lab_l_star = $1,
			lab_a_star = $2,
			lab_b_star = $3,
			delta_e = $4,
			calcium_concentration = $5,
			interpretation = $6,
			status = $7,
			qc_passed = $8,
			qc_notes = $9,
			updated_at = $10
		WHERE id = $11
	`

	result, err := r.db.ExecContext(ctx, query,
		tr.LabLStar,
		tr.LabAStar,
		tr.LabBStar,
		tr.DeltaE,
		tr.CalciumConcentration,
		tr.Interpretation,
		tr.Status,
		tr.QCPassed,
		nullString(tr.QCNotes),
		time.Now(),
		tr.ID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("test result not found")
	}

	return nil
}

func (r *postgresTestResultRepo) Validate(ctx context.Context, id uuid.UUID, validatedBy uuid.UUID) error {
	query := `
		UPDATE test_results
		SET 
			status = 'validated',
			validated_by = $1,
			validated_at = $2,
			is_locked = true,
			updated_at = $3
		WHERE id = $4
	`

	result, err := r.db.ExecContext(ctx, query, validatedBy, time.Now(), time.Now(), id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("test result not found")
	}

	return nil
}

func (r *postgresTestResultRepo) GetPending(ctx context.Context, limit int) ([]*TestResult, error) {
	query := `
		SELECT 
			id, patient_id, requested_by, sample_id, test_date,
			lab_l_star, lab_a_star, lab_b_star, delta_e,
			result_encrypted, result_iv, calcium_concentration, calcium_unit,
			reference_range_low, reference_range_high, interpretation,
			status, validated_by, validated_at, qc_passed, qc_notes,
			is_locked, created_at, updated_at
		FROM test_results
		WHERE status = 'pending'
		ORDER BY test_date ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*TestResult
	for rows.Next() {
		tr := &TestResult{}
		err := rows.Scan(
			&tr.ID,
			&tr.PatientID,
			&tr.RequestedBy,
			&tr.SampleID,
			&tr.TestDate,
			&tr.LabLStar,
			&tr.LabAStar,
			&tr.LabBStar,
			&tr.DeltaE,
			&tr.ResultEncrypted,
			&tr.ResultIV,
			&tr.CalciumConcentration,
			&tr.CalciumUnit,
			&tr.ReferenceRangeLow,
			&tr.ReferenceRangeHigh,
			&tr.Interpretation,
			&tr.Status,
			&tr.ValidatedBy,
			&tr.ValidatedAt,
			&tr.QCPassed,
			&tr.QCNotes,
			&tr.IsLocked,
			&tr.CreatedAt,
			&tr.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, tr)
	}

	return results, rows.Err()
}

// postgresPatientRepo implements PatientRepository
type postgresPatientRepo struct {
	db *sql.DB
}

// NewPatientRepository creates a new PostgreSQL patient repository
func NewPatientRepository(db *sql.DB) PatientRepository {
	return &postgresPatientRepo{db: db}
}

func (r *postgresPatientRepo) Create(ctx context.Context, p *Patient) error {
	query := `
		INSERT INTO patients (
			id, patient_name_encrypted, patient_name_iv, patient_name_hash,
			date_of_birth, gender, medical_record_number, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.ExecContext(ctx, query,
		p.ID,
		p.PatientNameEncrypted,
		p.PatientNameIV,
		p.PatientNameHash,
		p.DateOfBirth,
		p.Gender,
		p.MedicalRecordNumber,
		nullUUID(p.CreatedBy),
		p.CreatedAt,
		p.UpdatedAt,
	)

	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok {
			if pgErr.Code == "23505" { // unique_violation
				return errors.New("medical record number already exists")
			}
		}
		return err
	}

	return nil
}

func (r *postgresPatientRepo) GetByID(ctx context.Context, id uuid.UUID) (*Patient, error) {
	query := `
		SELECT 
			id, patient_name_encrypted, patient_name_iv, patient_name_hash,
			date_of_birth, gender, medical_record_number, created_by, created_at, updated_at
		FROM patients
		WHERE id = $1
	`

	p := &Patient{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.PatientNameEncrypted,
		&p.PatientNameIV,
		&p.PatientNameHash,
		&p.DateOfBirth,
		&p.Gender,
		&p.MedicalRecordNumber,
		&p.CreatedBy,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("patient not found")
	}
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (r *postgresPatientRepo) GetByMRN(ctx context.Context, mrn string) (*Patient, error) {
	query := `
		SELECT 
			id, patient_name_encrypted, patient_name_iv, patient_name_hash,
			date_of_birth, gender, medical_record_number, created_by, created_at, updated_at
		FROM patients
		WHERE medical_record_number = $1
	`

	p := &Patient{}
	err := r.db.QueryRowContext(ctx, query, mrn).Scan(
		&p.ID,
		&p.PatientNameEncrypted,
		&p.PatientNameIV,
		&p.PatientNameHash,
		&p.DateOfBirth,
		&p.Gender,
		&p.MedicalRecordNumber,
		&p.CreatedBy,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("patient not found")
	}
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (r *postgresPatientRepo) GetByNameHash(ctx context.Context, nameHash string) (*Patient, error) {
	query := `
		SELECT 
			id, patient_name_encrypted, patient_name_iv, patient_name_hash,
			date_of_birth, gender, medical_record_number, created_by, created_at, updated_at
		FROM patients
		WHERE patient_name_hash = $1
	`

	p := &Patient{}
	err := r.db.QueryRowContext(ctx, query, nameHash).Scan(
		&p.ID,
		&p.PatientNameEncrypted,
		&p.PatientNameIV,
		&p.PatientNameHash,
		&p.DateOfBirth,
		&p.Gender,
		&p.MedicalRecordNumber,
		&p.CreatedBy,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("patient not found")
	}
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (r *postgresPatientRepo) Update(ctx context.Context, p *Patient) error {
	query := `
		UPDATE patients
		SET 
			patient_name_encrypted = $1,
			patient_name_iv = $2,
			patient_name_hash = $3,
			date_of_birth = $4,
			gender = $5,
			updated_at = $6
		WHERE id = $7
	`

	result, err := r.db.ExecContext(ctx, query,
		p.PatientNameEncrypted,
		p.PatientNameIV,
		p.PatientNameHash,
		p.DateOfBirth,
		p.Gender,
		time.Now(),
		p.ID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("patient not found")
	}

	return nil
}

// postgresCalibrationRepo implements CalibrationRepository
type postgresCalibrationRepo struct {
	db *sql.DB
}

// NewCalibrationRepository creates a new PostgreSQL calibration repository
func NewCalibrationRepository(db *sql.DB) CalibrationRepository {
	return &postgresCalibrationRepo{db: db}
}

func (r *postgresCalibrationRepo) Create(ctx context.Context, c *Calibration) error {
	query := `
		INSERT INTO calibrations (
			id, batch_number, reagent_lot, pad_type, temperature, humidity, illumination,
			coef_a, coef_b, coef_c, r_squared, std_error, limit_of_detection, limit_of_quantification,
			valid_from, valid_until, created_by, approved_by, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
	`

	_, err := r.db.ExecContext(ctx, query,
		c.ID,
		c.BatchNumber,
		c.ReagentLot,
		c.PadType,
		c.Temperature,
		c.Humidity,
		c.Illumination,
		c.CoefA,
		c.CoefB,
		c.CoefC,
		c.RSquared,
		c.StdError,
		c.LimitOfDetection,
		c.LimitOfQuantification,
		c.ValidFrom,
		c.ValidUntil,
		nullUUID(c.CreatedBy),
		nullUUID(c.ApprovedBy),
		c.IsActive,
		c.CreatedAt,
		c.UpdatedAt,
	)

	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok {
			if pgErr.Code == "23505" { // unique_violation
				return errors.New("batch number already exists")
			}
		}
		return err
	}

	return nil
}

func (r *postgresCalibrationRepo) GetActive(ctx context.Context) (*Calibration, error) {
	query := `
		SELECT 
			id, batch_number, reagent_lot, pad_type, temperature, humidity, illumination,
			coef_a, coef_b, coef_c, r_squared, std_error, limit_of_detection, limit_of_quantification,
			valid_from, valid_until, created_by, approved_by, is_active, created_at, updated_at
		FROM calibrations
		WHERE is_active = true 
		  AND valid_from <= CURRENT_DATE 
		  AND valid_until >= CURRENT_DATE
		ORDER BY created_at DESC
		LIMIT 1
	`

	c := &Calibration{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&c.ID,
		&c.BatchNumber,
		&c.ReagentLot,
		&c.PadType,
		&c.Temperature,
		&c.Humidity,
		&c.Illumination,
		&c.CoefA,
		&c.CoefB,
		&c.CoefC,
		&c.RSquared,
		&c.StdError,
		&c.LimitOfDetection,
		&c.LimitOfQuantification,
		&c.ValidFrom,
		&c.ValidUntil,
		&c.CreatedBy,
		&c.ApprovedBy,
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("no active calibration found")
	}
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (r *postgresCalibrationRepo) GetByBatchNumber(ctx context.Context, batchNumber string) (*Calibration, error) {
	query := `
		SELECT 
			id, batch_number, reagent_lot, pad_type, temperature, humidity, illumination,
			coef_a, coef_b, coef_c, r_squared, std_error, limit_of_detection, limit_of_quantification,
			valid_from, valid_until, created_by, approved_by, is_active, created_at, updated_at
		FROM calibrations
		WHERE batch_number = $1
	`

	c := &Calibration{}
	err := r.db.QueryRowContext(ctx, query, batchNumber).Scan(
		&c.ID,
		&c.BatchNumber,
		&c.ReagentLot,
		&c.PadType,
		&c.Temperature,
		&c.Humidity,
		&c.Illumination,
		&c.CoefA,
		&c.CoefB,
		&c.CoefC,
		&c.RSquared,
		&c.StdError,
		&c.LimitOfDetection,
		&c.LimitOfQuantification,
		&c.ValidFrom,
		&c.ValidUntil,
		&c.CreatedBy,
		&c.ApprovedBy,
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("calibration not found")
	}
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (r *postgresCalibrationRepo) GetValidForDate(ctx context.Context, date time.Time) (*Calibration, error) {
	query := `
		SELECT 
			id, batch_number, reagent_lot, pad_type, temperature, humidity, illumination,
			coef_a, coef_b, coef_c, r_squared, std_error, limit_of_detection, limit_of_quantification,
			valid_from, valid_until, created_by, approved_by, is_active, created_at, updated_at
		FROM calibrations
		WHERE valid_from <= $1 
		  AND valid_until >= $1
		  AND is_active = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	c := &Calibration{}
	err := r.db.QueryRowContext(ctx, query, date).Scan(
		&c.ID,
		&c.BatchNumber,
		&c.ReagentLot,
		&c.PadType,
		&c.Temperature,
		&c.Humidity,
		&c.Illumination,
		&c.CoefA,
		&c.CoefB,
		&c.CoefC,
		&c.RSquared,
		&c.StdError,
		&c.LimitOfDetection,
		&c.LimitOfQuantification,
		&c.ValidFrom,
		&c.ValidUntil,
		&c.CreatedBy,
		&c.ApprovedBy,
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("no valid calibration found for date")
	}
	if err != nil {
		return nil, err
	}

	return c, nil
}

// Helper functions

func nullUUID(id uuid.UUID) interface{} {
	if id == uuid.Nil {
		return nil
	}
	return id
}

func nullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// HexToBytes converts hex string to byte slice
func HexToBytes(hexStr string) ([]byte, error) {
	return hex.DecodeString(hexStr)
}

// BytesToHex converts byte slice to hex string
func BytesToHex(data []byte) string {
	return hex.EncodeToString(data)
}
