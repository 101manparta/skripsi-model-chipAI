# NEPHRO-DETECT Technical Blueprint
## Sistem Deteksi Dini Batu Ginjal (Nefrolitiasis) Berbasis μPADs

**Author:** I Nyoman Parta Yasa  
**Version:** 1.0.0  
**Target Accuracy:** 99% Clinical Accuracy  
**Date:** March 2026

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [System Architecture Overview](#2-system-architecture-overview)
3. [Module 1: Image Processing (99% Accuracy)](#3-module-1-image-processing)
4. [Module 2: Backend Architecture (Golang)](#4-module-2-backend-architecture)
5. [Module 3: Mathematical Validation](#5-module-3-mathematical-validation)
6. [Module 4: Security (MED-SPEC)](#6-module-4-security)
7. [Sensor Calibration Protocol](#7-sensor-calibration-protocol)
8. [API Specification](#8-api-specification)
9. [Deployment Guide](#9-deployment-guide)

---

## 1. Executive Summary

### 1.1 Project Overview

Nephro-Detect adalah sistem deteksi dini nefrolitiasis (batu ginjal) yang mengintegrasikan:
- **μPADs (Microfluidic Paper-based Analytical Device)** untuk sampling biologis
- **Kimia Analitik** dengan deteksi kolorimetri kalsium
- **High-Performance Backend** berbasis Golang dengan Clean Architecture

### 1.2 Target Kinerja

| Metrik | Target |
|--------|--------|
| Akurasi Klinis | ≥ 99% |
| Sensitivitas | ≥ 98% |
| Spesifisitas | ≥ 99% |
| Limit of Detection | 0.5 mg/dL |
| Limit of Quantification | 1.0 mg/dL |
| Range Linearitas | 5-15 mg/dL |

### 1.3 Teknologi Stack

```
┌─────────────────────────────────────────────────────────────┐
│                      CLIENT LAYER                           │
│  μPAD Scanner / Smartphone Camera / Dedicated Device        │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                    API GATEWAY (HTTPS)                      │
│  TLS 1.3, Rate Limiting, Request Validation                 │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                   APPLICATION LAYER                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Delivery  │  │   Usecase   │  │    Repository       │  │
│  │  (HTTP/REST)│  │ (Business   │  │   (PostgreSQL +     │  │
│  │             │  │   Logic)    │  │    Encryption)      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                    PACKAGE LAYER                            │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────────────┐ │
│  │ Image Proc   │ │ Color Conv   │ │ Security (JWT/AES)   │ │
│  │ (Homomorphic)│ │ (CIELAB/ΔE)  │ │ (RSA-256/AES-256)    │ │
│  └──────────────┘ └──────────────┘ └──────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

---

## 2. System Architecture Overview

### 2.1 Clean Architecture Structure

```
skripsi-model-chipAI/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── delivery/
│   │   └── http/
│   │       └── handler.go       # HTTP handlers & middleware
│   ├── usecase/
│   │   └── calcium_calculator.go # Business logic
│   └── repository/
│       └── postgres.go          # Data access layer
├── pkg/
│   ├── colorconverter/
│   │   └── cielab.go            # RGB↔CIELAB, ΔE calculation
│   ├── crypto/
│   │   └── encryption.go        # AES-256 encryption
│   ├── imageproc/
│   │   ├── homomorphic.go       # Homomorphic filtering
│   │   └── color_correction.go  # White balance correction
│   └── security/
│       └── jwt.go               # JWT RSA-256 implementation
├── migrations/
│   └── 001_init_schema.sql      # Database schema
├── configs/
│   └── config.yaml              # Configuration file
└── docs/
    └── TECHNICAL_BLUEPRINT.md   # This document
```

### 2.2 Data Flow

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  μPAD Image │ ──▶ │  Image Proc │ ──▶ │  Color Conv │
│  (RGB Raw)  │     │  (Filter)   │     │  (CIELAB)   │
└─────────────┘     └─────────────┘     └─────────────┘
                                              │
                                              ▼
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  Encrypted  │ ◀── │  PostgreSQL │ ◀── │  Polynomial │
│  Storage    │     │  (Audit)    │     │  Regression │
└─────────────┘     └─────────────┘     └─────────────┘
```

---

## 3. Module 1: Image Processing (99% Accuracy)

### 3.1 Homomorphic Filtering

**Tujuan:** Menormalkan pencahayaan tidak merata pada citra kertas μPAD.

**Prinsip Matematis:**

Citra dapat dimodelkan sebagai produk dari iluminasi dan reflektansi:

$$I(x, y) = i(x, y) \cdot r(x, y)$$

Dimana:
- $I(x, y)$ = Intensitas citra
- $i(x, y)$ = Komponen iluminasi (low-frequency)
- $r(x, y)$ = Komponen reflektansi (high-frequency)

**Algoritma:**

1. **Log Transform:** $\ln(I) = \ln(i) + \ln(r)$
2. **FFT:** Transformasi ke domain frekuensi
3. **Gaussian High-Pass Filter:**
   $$H(u, v) = (\beta - \alpha) \cdot \left[1 - e^{-\frac{D^2(u,v)}{2D_0^2}}\right] + \alpha$$
4. **Inverse FFT:** Kembali ke domain spasial
5. **Exponential:** $I_{enhanced} = e^{\text{filtered}}$

**Parameter Optimal:**
```go
alpha  = 0.5   // Gain untuk low-frequency
beta   = 1.5   // Gain untuk high-frequency
cutoff = 50.0  // D0 cutoff frequency
order  = 2.0   // Filter order
```

### 3.2 Reference-Based Color Correction

**Tujuan:** Kalibrasi warna real-time menggunakan area putih pada μPAD.

**Algoritma White Balance (Von Kries Adaptation):**

1. Deteksi area referensi putih pada kertas
2. Hitung nilai RGB aktual: $(R_{avg}, G_{avg}, B_{avg})$
3. Hitung gain factors:
   $$gain_R = \frac{R_{ref}}{R_{avg}}, \quad gain_G = \frac{G_{ref}}{G_{avg}}, \quad gain_B = \frac{B_{ref}}{B_{avg}}$$
4. Apply gamma correction: $gain' = gain^{\gamma}$ where $\gamma = 1/2.2$
5. Koreksi semua pixel: $R' = R \cdot gain_R$, dll.

**Reference Values (D65 Illuminant):**
```go
RefR = 245  // Slightly off pure white for paper base
RefG = 245
RefB = 250  // Paper typically has slight blue tint
```

### 3.3 RGB to CIELAB Transformation

**Formula Lengkap (LaTeX):**

$$\text{STEP 1: Gamma Correction Removal}$$

$$C_{linear} = \begin{cases}
\frac{C_{sRGB}}{12.92}, & \text{if } C_{sRGB} \leq 0.04045 \\
\left(\frac{C_{sRGB} + 0.055}{1.055}\right)^{2.4}, & \text{if } C_{sRGB} > 0.04045
\end{cases}$$

$$\text{STEP 2: RGB to XYZ}$$

$$\begin{bmatrix} X \\ Y \\ Z \end{bmatrix} = \begin{bmatrix}
0.4124564 & 0.3575761 & 0.1804375 \\
0.2126729 & 0.7151522 & 0.0721750 \\
0.0193339 & 0.1191920 & 0.9503041
\end{bmatrix} \begin{bmatrix} R_{linear} \\ G_{linear} \\ B_{linear} \end{bmatrix}$$

$$\text{STEP 3: XYZ to CIELAB}$$

$$f(t) = \begin{cases}
t^{1/3}, & \text{if } t > \delta^3 \\
\frac{t}{3\delta^2} + \frac{4}{29}, & \text{otherwise}
\end{cases}$$

$$L^* = 116 \cdot f\left(\frac{Y}{Y_n}\right) - 16$$

$$a^* = 500 \cdot \left[f\left(\frac{X}{X_n}\right) - f\left(\frac{Y}{Y_n}\right)\right]$$

$$b^* = 200 \cdot \left[f\left(\frac{Y}{Y_n}\right) - f\left(\frac{Z}{Z_n}\right)\right]$$

### 3.4 Mengapa L* dan b* adalah Prediktor Terbaik

**Justifikasi Klinis:**

| Komponen | Relevansi untuk Deteksi Kalsium |
|----------|--------------------------------|
| **L* (Lightness)** | Kompleks kalsium-reaktif meningkatkan absorpsi cahaya → menurunkan L*. Berhubungan langsung dengan Hukum Beer-Lambert. |
| **b* (Yellow-Blue)** | Reaksi kolorimetri Arsenazo III: kuning → ungu. Perubahan dominan pada kanal yellow-blue. |
| **a* (Green-Red)** | Minimal variation; bukan kanal utama untuk reaksi ini. |

**Model Prediksi:**

$$[Ca^{2+}] = \alpha_0 + \alpha_1 L^* + \alpha_2 b^* + \alpha_3 (L^*)^2 + \alpha_4 (b^*)^2 + \alpha_5 L^* b^*$$

---

## 4. Module 2: Backend Architecture (Golang)

### 4.1 API Logic Flow

```
POST /api/v1/calcium/analyze
         │
         ▼
┌─────────────────┐
│ 1. Auth (JWT)   │
│    - Validate   │
│    - Extract    │
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 2. Validation   │
│    - RGB range  │
│    - Patient ID │
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 3. Normalize    │
│    - White bal. │
│    - Gamma corr.│
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 4. Convert      │
│    RGB → CIELAB │
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 5. Calculate ΔE │
│    from blank   │
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 6. Polynomial   │
│    Regression   │
│    C = aΔE²+bΔE+c
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 7. Encrypt &    │
│    Store (AES)  │
└─────────────────┘
         │
         ▼
┌─────────────────┐
│ 8. Return JSON  │
│    Result       │
└─────────────────┘
```

### 4.2 Non-Linear Polynomial Regression

**Implementasi Beer-Lambert dengan Koreksi Non-Linear:**

```go
// C = a(ΔE)² + b(ΔE) + c
func CalculateFromDeltaE(deltaE float64, cal *Calibration) float64 {
    concentration := cal.CoefA * math.Pow(deltaE, 2) + 
                     cal.CoefB * deltaE + 
                     cal.CoefC
    
    // Ensure non-negative
    if concentration < 0 {
        concentration = 0
    }
    
    return concentration
}
```

**Koefisien dari Kalibrasi:**
- `coef_a`: Quadratic term (non-linear saturation)
- `coef_b`: Linear term (Beer-Lambert region)
- `coef_c`: Blank/intercept

---

## 5. Module 3: Mathematical Validation

### 5.1 Regresi Polinomial Derajat 2

**Formula:**

$$C = a(\Delta E)^2 + b(\Delta E) + c$$

**Dimana:**
- $C$ = Konsentrasi kalsium (mg/dL)
- $\Delta E$ = Jarak warna Euklidian dari standar kontrol
- $a, b, c$ = Koefisien regresi dari kalibrasi

**Delta E Calculation (CIE76):**

$$\Delta E^*_{ab} = \sqrt{(L^*_2 - L^*_1)^2 + (a^*_2 - a^*_1)^2 + (b^*_2 - b^*_1)^2}$$

### 5.2 Validasi Klinis

**Quality Control Metrics:**

| Parameter | Acceptance Criteria |
|-----------|---------------------|
| R² | ≥ 0.99 |
| CV (Coefficient of Variation) | ≤ 5% |
| Recovery | 95-105% |
| Linearity Range | 5-15 mg/dL |

**Westgard Rules untuk QC:**
- 1₂₅: One control > 2SD (warning)
- 1₃₅: One control > 3SD (reject)
- 2₂₅: Two consecutive > 2SD same side (reject)

---

## 6. Module 4: Security (MED-SPEC)

### 6.1 JWT dengan RSA-256

**Struktur Token:**

```json
{
  "alg": "RS256",
  "typ": "JWT",
  "kid": "nephro-key-1"
}
```

**Claims:**

```json
{
  "sub": "user-uuid",
  "name": "Full Name",
  "email": "user@hospital.com",
  "role": "analyst",
  "iat": 1516239022,
  "exp": 1516242622,
  "iss": "nephro-detect",
  "aud": "medical-staff",
  "jti": "unique-token-id"
}
```

**Signature:**

$$\text{Signature} = \text{RSASSA-PKCS1-v1_5}(SHA256(\text{header.payload}), \text{private\_key})$$

### 6.2 AES-256-CBC Encryption

**Database Encryption Schema:**

```sql
-- Encrypted columns
patient_name_encrypted BYTEA NOT NULL,
patient_name_iv BYTEA NOT NULL,
result_encrypted BYTEA NOT NULL,
result_iv BYTEA NOT NULL
```

**Encryption Process:**

1. Generate random 16-byte IV
2. Apply PKCS#7 padding
3. Encrypt with AES-256-CBC
4. Store ciphertext + IV

### 6.3 Audit Trail (Immutable)

**Hash Chaining untuk Integritas:**

```
Block N-1: hash_prev = SHA256(data_N-1)
Block N:   hash_curr = SHA256(hash_prev || data_N || timestamp)
```

**Trigger-based Logging:**
- Setiap INSERT/UPDATE/DELETE dicatat
- Hash chaining mencegah tampering
- Compliance: HIPAA, GDPR

---

## 7. Sensor Calibration Protocol

### 7.1 Prosedur Kalibrasi

**Step 1: Preparation**

1. Siapkan 5 standar kalsium: 0, 5, 7.5, 10, 12.5, 15 mg/dL
2. Kondisi lingkungan: 25°C ± 2°C, RH 50% ± 10%
3. Illuminasi: D65 standard (6500K)

**Step 2: Measurement**

1. Apply each standard to μPAD
2. Wait for reaction completion (5 minutes)
3. Capture image under controlled lighting
4. Apply homomorphic filtering
5. Apply white balance correction
6. Extract CIELAB values from reaction zone

**Step 3: Regression**

1. Calculate ΔE for each standard (from blank)
2. Fit polynomial: $C = a(\Delta E)^2 + b(\Delta E) + c$
3. Calculate R², standard error
4. Validate: R² ≥ 0.99

**Step 4: Validation**

1. Test with QC samples (low, normal, high)
2. Verify recovery: 95-105%
3. Verify precision: CV ≤ 5%

### 7.2 Acceptance Criteria

| Parameter | Criterion |
|-----------|-----------|
| R² | ≥ 0.99 |
| LOD | ≤ 0.5 mg/dL |
| LOQ | ≤ 1.0 mg/dL |
| Linearity | 5-15 mg/dL |
| Accuracy | 95-105% recovery |
| Precision | CV ≤ 5% |

---

## 8. API Specification

### 8.1 Authentication Endpoints

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "analyst",
  "password": "secure_password"
}

Response:
{
  "success": true,
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

### 8.2 Calcium Analysis Endpoint

```http
POST /api/v1/calcium/analyze
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "patient_id": "550e8400-e29b-41d4-a716-446655440000",
  "color": {
    "r": 128,
    "g": 64,
    "b": 192
  }
}

Response:
{
  "success": true,
  "message": "Analysis completed",
  "data": {
    "test_result_id": "uuid",
    "calcium_concentration": 9.85,
    "calcium_unit": "mg/dL",
    "interpretation": "NORMAL: Calcium 9.85 mg/dL within reference range",
    "lab_l_star": 45.2,
    "lab_a_star": 12.5,
    "lab_b_star": -35.8,
    "delta_e": 52.3,
    "qc_passed": true
  }
}
```

---

## 9. Deployment Guide

### 9.1 Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Docker (optional)

### 9.2 Environment Variables

```bash
# Server
PORT=:8080
ENVIRONMENT=production

# Database
DATABASE_URL=postgres://user:pass@localhost:5432/nephro_detect?sslmode=disable

# Security
ENCRYPTION_KEY=32-byte-secret-key-change-in-production
JWT_PRIVATE_KEY_PATH=/secure/path/private_key.pem
JWT_KEY_ID=nephro-key-1
```

### 9.3 Build & Run

```bash
# Install dependencies
go mod download

# Run migrations
psql -U postgres -d nephro_detect -f migrations/001_init_schema.sql

# Build
go build -o nephro-detect ./cmd/api

# Run
./nephro-detect
```

### 9.4 Docker Deployment

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o nephro-detect ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/nephro-detect .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./nephro-detect"]
```

---

## Appendix A: References

1. **CIE 1976 Color Space:** Commission Internationale de l'Éclairage
2. **Beer-Lambert Law:** Analytical Chemistry fundamentals
3. **HIPAA Security Rule:** 45 CFR Part 160 and Subparts A and C of Part 164
4. **NIST FIPS 197:** Advanced Encryption Standard (AES)
5. **RFC 7519:** JSON Web Token (JWT)
6. **Westgard QC:** Basic QC Practices, 4th Edition

---

## Appendix B: Change Log

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0.0 | Mar 2026 | I Nyoman Parta Yasa | Initial release |

---

*Document Classification: CONFIDENTIAL*  
*© 2026 Nephro-Detect Project. All rights reserved.*
