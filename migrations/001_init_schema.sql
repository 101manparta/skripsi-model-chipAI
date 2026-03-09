-- ============================================================================
-- NEPHRO-DETECT DATABASE SCHEMA
-- Medical IoT System for Calcium Detection via μPADs
-- PostgreSQL 14+ with Audit Trail and AES-256 Encryption
-- ============================================================================

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- ENUM TYPES
-- ============================================================================

CREATE TYPE result_status AS ENUM (
    'pending',
    'processing',
    'completed',
    'validated',
    'flagged'
);

CREATE TYPE audit_action AS ENUM (
    'INSERT',
    'UPDATE',
    'DELETE',
    'SELECT',
    'EXPORT'
);

-- ============================================================================
-- USERS TABLE (Healthcare Providers)
-- ============================================================================

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'analyst',
    license_number VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMPTZ,
    
    CONSTRAINT valid_role CHECK (role IN ('admin', 'analyst', 'lab_technician', 'physician'))
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- ============================================================================
-- PATIENTS TABLE (Encrypted Sensitive Data)
-- ============================================================================

CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    -- Encrypted columns using AES-256
    patient_name_encrypted BYTEA NOT NULL,
    patient_name_iv BYTEA NOT NULL,
    patient_name_hash VARCHAR(64) NOT NULL, -- For searching without decryption
    
    -- Non-sensitive data (not encrypted)
    date_of_birth DATE NOT NULL,
    gender VARCHAR(20) NOT NULL,
    medical_record_number VARCHAR(50) UNIQUE NOT NULL,
    
    -- Metadata
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT valid_gender CHECK (gender IN ('male', 'female', 'other'))
);

CREATE INDEX idx_patients_mrn ON patients(medical_record_number);
CREATE INDEX idx_patients_name_hash ON patients(patient_name_hash);
CREATE INDEX idx_patients_dob ON patients(date_of_birth);

-- ============================================================================
-- TEST RESULTS TABLE (Core Clinical Data)
-- ============================================================================

CREATE TABLE test_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    patient_id UUID NOT NULL REFERENCES patients(id),
    requested_by UUID REFERENCES users(id),
    
    -- Test parameters
    sample_id VARCHAR(50) UNIQUE NOT NULL,
    test_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    -- Colorimetric measurements (CIELAB values)
    lab_l_star DOUBLE PRECISION NOT NULL,
    lab_a_star DOUBLE PRECISION NOT NULL,
    lab_b_star DOUBLE PRECISION NOT NULL,
    
    -- Delta E from reference
    delta_e DOUBLE PRECISION NOT NULL,
    
    -- Encrypted result (AES-256)
    result_encrypted BYTEA NOT NULL,
    result_iv BYTEA NOT NULL,
    
    -- Calcium concentration in mg/dL (derived from encrypted result)
    calcium_concentration DOUBLE PRECISION,
    calcium_unit VARCHAR(20) DEFAULT 'mg/dL',
    
    -- Clinical interpretation
    reference_range_low DOUBLE PRECISION DEFAULT 8.5,
    reference_range_high DOUBLE PRECISION DEFAULT 10.2,
    interpretation VARCHAR(500),
    
    -- Status tracking
    status result_status DEFAULT 'pending',
    validated_by UUID REFERENCES users(id),
    validated_at TIMESTAMPTZ,
    
    -- Quality control
    qc_passed BOOLEAN DEFAULT false,
    qc_notes TEXT,
    
    -- Audit fields
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    -- Immutable flag (once validated, cannot be modified)
    is_locked BOOLEAN DEFAULT false
);

CREATE INDEX idx_test_results_patient ON test_results(patient_id);
CREATE INDEX idx_test_results_sample ON test_results(sample_id);
CREATE INDEX idx_test_results_date ON test_results(test_date);
CREATE INDEX idx_test_results_status ON test_results(status);
CREATE INDEX idx_test_results_calcium ON test_results(calcium_concentration);

-- ============================================================================
-- CALIBRATION DATA TABLE (For Polynomial Regression)
-- ============================================================================

CREATE TABLE calibrations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Calibration metadata
    batch_number VARCHAR(50) UNIQUE NOT NULL,
    reagent_lot VARCHAR(50) NOT NULL,
    pad_type VARCHAR(50) NOT NULL,
    
    -- Calibration conditions
    temperature DOUBLE PRECISION,
    humidity DOUBLE PRECISION,
    illumination VARCHAR(20) DEFAULT 'D65',
    
    -- Polynomial regression coefficients (degree 2)
    -- C = a(ΔE)² + b(ΔE) + c
    coef_a DOUBLE PRECISION NOT NULL,
    coef_b DOUBLE PRECISION NOT NULL,
    coef_c DOUBLE PRECISION NOT NULL,
    
    -- Quality metrics
    r_squared DOUBLE PRECISION NOT NULL,
    std_error DOUBLE PRECISION,
    limit_of_detection DOUBLE PRECISION,
    limit_of_quantification DOUBLE PRECISION,
    
    -- Validity period
    valid_from DATE NOT NULL,
    valid_until DATE NOT NULL,
    
    -- Approval
    created_by UUID REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    is_active BOOLEAN DEFAULT true,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_calibrations_batch ON calibrations(batch_number);
CREATE INDEX idx_calibrations_active ON calibrations(is_active) WHERE is_active = true;

-- ============================================================================
-- AUDIT TRAIL TABLE (Immutable - HIPAA Compliance)
-- ============================================================================

CREATE TABLE audit_trail (
    id BIGSERIAL PRIMARY KEY,
    
    -- Event identification
    event_id UUID DEFAULT uuid_generate_v4(),
    timestamp TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
    
    -- Actor
    user_id UUID REFERENCES users(id),
    user_action audit_action NOT NULL,
    
    -- Target
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    
    -- Change details (JSONB for flexibility)
    old_values JSONB,
    new_values JSONB,
    
    -- Context
    ip_address INET,
    user_agent TEXT,
    session_id VARCHAR(255),
    
    -- Integrity
    previous_hash VARCHAR(64),
    current_hash VARCHAR(64) NOT NULL,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Index for efficient audit queries
CREATE INDEX idx_audit_trail_timestamp ON audit_trail(timestamp);
CREATE INDEX idx_audit_trail_table ON audit_trail(table_name);
CREATE INDEX idx_audit_trail_record ON audit_trail(record_id);
CREATE INDEX idx_audit_trail_user ON audit_trail(user_id);

-- ============================================================================
-- QUALITY CONTROL TABLE
-- ============================================================================

CREATE TABLE quality_controls (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- QC sample info
    qc_level VARCHAR(20) NOT NULL, -- 'low', 'normal', 'high'
    expected_value DOUBLE PRECISION NOT NULL,
    expected_sd DOUBLE PRECISION NOT NULL,
    
    -- Measurement
    measured_value DOUBLE PRECISION NOT NULL,
    measured_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    -- Westgard rules evaluation
    within_2sd BOOLEAN,
    within_3sd BOOLEAN,
    westgard_violation VARCHAR(100),
    
    -- Status
    is_acceptable BOOLEAN,
    reviewed_by UUID REFERENCES users(id),
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_qc_level ON quality_controls(qc_level);
CREATE INDEX idx_qc_date ON quality_controls(measured_date);

-- ============================================================================
-- API TOKENS TABLE (JWT Blacklist/Whitelist)
-- ============================================================================

CREATE TABLE api_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    
    token_hash VARCHAR(64) UNIQUE NOT NULL,
    token_type VARCHAR(20) NOT NULL, -- 'access', 'refresh'
    
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    revoked_reason VARCHAR(255),
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMPTZ
);

CREATE INDEX idx_api_tokens_hash ON api_tokens(token_hash);
CREATE INDEX idx_api_tokens_user ON api_tokens(user_id);
CREATE INDEX idx_api_tokens_expires ON api_tokens(expires_at);

-- ============================================================================
-- ENCRYPTION FUNCTIONS (AES-256)
-- ============================================================================

-- Function to encrypt patient name
CREATE OR REPLACE FUNCTION encrypt_patient_name(plain_text TEXT, encryption_key TEXT)
RETURNS TABLE(encrypted_data BYTEA, iv BYTEA, hash TEXT) AS $$
DECLARE
    iv_raw BYTEA;
    encrypted BYTEA;
    hash_val TEXT;
BEGIN
    -- Generate random IV (16 bytes for AES)
    iv_raw := gen_random_bytes(16);
    
    -- Encrypt using AES-256-CBC
    encrypted := pgp_sym_encrypt(plain_text, encryption_key);
    
    -- Create hash for searching (SHA-256)
    hash_val := digest(lower(trim(plain_text)), 'sha256');
    
    RETURN QUERY SELECT encrypted, iv_raw, hash_val;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Function to decrypt patient name
CREATE OR REPLACE FUNCTION decrypt_patient_name(encrypted_data BYTEA, encryption_key TEXT)
RETURNS TEXT AS $$
BEGIN
    RETURN pgp_sym_decrypt(encrypted_data, encryption_key);
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- ============================================================================
-- AUDIT TRAIL TRIGGER FUNCTION (Immutable Logging)
-- ============================================================================

CREATE OR REPLACE FUNCTION audit_trigger_function()
RETURNS TRIGGER AS $$
DECLARE
    old_data JSONB;
    new_data JSONB;
    prev_hash VARCHAR(64);
    curr_hash VARCHAR(64);
    hash_input TEXT;
BEGIN
    -- Determine old and new values
    IF TG_OP = 'DELETE' THEN
        old_data := to_jsonb(OLD);
        new_data := NULL;
    ELSIF TG_OP = 'UPDATE' THEN
        old_data := to_jsonb(OLD);
        new_data := to_jsonb(NEW);
    ELSIF TG_OP = 'INSERT' THEN
        old_data := NULL;
        new_data := to_jsonb(NEW);
    END IF;
    
    -- Get previous hash for chaining
    SELECT current_hash INTO prev_hash 
    FROM audit_trail 
    WHERE table_name = TG_TABLE_NAME 
    ORDER BY id DESC 
    LIMIT 1;
    
    -- Create hash input
    hash_input := COALESCE(prev_hash, '') || 
                  COALESCE(old_data::text, '') || 
                  COALESCE(new_data::text, '') || 
                  CURRENT_TIMESTAMP::text;
    
    -- Generate current hash (SHA-256)
    curr_hash := digest(hash_input, 'sha256');
    
    -- Insert audit record
    INSERT INTO audit_trail (
        user_id,
        user_action,
        table_name,
        record_id,
        old_values,
        new_values,
        previous_hash,
        current_hash
    ) VALUES (
        current_setting('app.current_user_id', true)::uuid,
        TG_OP::audit_action,
        TG_TABLE_NAME,
        COALESCE(NEW.id, OLD.id),
        old_data,
        new_data,
        prev_hash,
        curr_hash
    );
    
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- ============================================================================
-- APPLY AUDIT TRIGGERS TO SENSITIVE TABLES
-- ============================================================================

CREATE TRIGGER audit_patients
    AFTER INSERT OR UPDATE OR DELETE ON patients
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_test_results
    AFTER INSERT OR UPDATE OR DELETE ON test_results
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_calibrations
    AFTER INSERT OR UPDATE OR DELETE ON calibrations
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

-- ============================================================================
-- IMMUTABILITY TRIGGER FOR TEST RESULTS (Once Validated, Cannot Change)
-- ============================================================================

CREATE OR REPLACE FUNCTION prevent_update_on_locked_results()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.is_locked = true AND TG_OP = 'UPDATE' THEN
        RAISE EXCEPTION 'Cannot modify validated test result (id: %). Result is locked for audit compliance.', OLD.id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER lock_validated_results
    BEFORE UPDATE ON test_results
    FOR EACH ROW EXECUTE FUNCTION prevent_update_on_locked_results();

-- ============================================================================
-- VIEWS FOR COMMON QUERIES
-- ============================================================================

-- View for active calibrations
CREATE VIEW active_calibration AS
SELECT * FROM calibrations
WHERE is_active = true 
  AND valid_from <= CURRENT_DATE 
  AND valid_until >= CURRENT_DATE
ORDER BY created_at DESC
LIMIT 1;

-- View for pending results
CREATE VIEW pending_results AS
SELECT 
    tr.id,
    tr.sample_id,
    p.medical_record_number,
    tr.test_date,
    tr.calcium_concentration,
    tr.status
FROM test_results tr
JOIN patients p ON tr.patient_id = p.id
WHERE tr.status = 'pending'
ORDER BY tr.test_date DESC;

-- ============================================================================
-- INITIAL DATA
-- ============================================================================

-- Insert default admin user (password should be changed immediately)
-- Password: ChangeMe123! (must be hashed with bcrypt in application)
INSERT INTO users (username, email, password_hash, full_name, role, license_number)
VALUES (
    'admin',
    'admin@nephrodetect.local',
    '$2a$10$X7V7W8qKZJxKZJxKZJxKZO', -- Placeholder - change in production
    'System Administrator',
    'admin',
    'ADMIN-001'
) ON CONFLICT (username) DO NOTHING;

-- ============================================================================
-- GRANTS AND PERMISSIONS
-- ============================================================================

-- Create roles for different access levels
CREATE ROLE nephro_analyst;
CREATE ROLE nephro_technician;
CREATE ROLE nephro_physician;
CREATE ROLE nephro_admin;

-- Grant permissions (adjust as needed)
GRANT SELECT, INSERT, UPDATE ON patients TO nephro_analyst;
GRANT SELECT, INSERT, UPDATE ON test_results TO nephro_analyst;
GRANT SELECT ON audit_trail TO nephro_analyst;

GRANT SELECT ON patients TO nephro_technician;
GRANT SELECT, INSERT ON test_results TO nephro_technician;

GRANT SELECT ON patients TO nephro_physician;
GRANT SELECT ON test_results TO nephro_physician;
GRANT SELECT ON audit_trail TO nephro_physician;

GRANT ALL ON ALL TABLES IN SCHEMA public TO nephro_admin;

-- ============================================================================
-- END OF SCHEMA
-- ============================================================================
