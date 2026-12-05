package models

import "time"

type Patient struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	FullName      string    `json:"full_name"`
	CURPEncrypted *string   `json:"-"`
	BirthDate     *string   `json:"birth_date"`
	Sex           *string   `json:"sex"`
	Phone         *string   `json:"phone"`
	Allergies     *string   `json:"allergies"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ClinicalNote struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	PatientID     int64      `json:"patient_id"`
	AuthorUserID  int64      `json:"author_user_id"`
	NoteType      string     `json:"note_type"`
	Content       string     `json:"content"`
	Version       int        `json:"version" db:",default"`
	AmendmentOfID *int64     `json:"amendment_of_id"`
	SignedAt      *time.Time `json:"signed_at"`
	SignatureHash *string    `json:"signature_hash"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (n *ClinicalNote) IsSigned() bool {
	return n != nil && n.SignedAt != nil
}

type LabOrder struct {
	ID          int64      `json:"id"`
	TenantID    int64      `json:"tenant_id"`
	PatientID   int64      `json:"patient_id"`
	StudyCode   string     `json:"study_code"`
	StudyName   string     `json:"study_name"`
	Status      string     `json:"status" db:",default"`
	ResultText  *string    `json:"result_text"`
	ValidatedAt *time.Time `json:"validated_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type HospitalAdmission struct {
	ID           int64      `json:"id"`
	TenantID     int64      `json:"tenant_id"`
	PatientID    int64      `json:"patient_id"`
	BedCode      string     `json:"bed_code"`
	Status       string     `json:"status" db:",default"`
	AdmittedAt   time.Time  `json:"admitted_at"`
	DischargedAt *time.Time `json:"discharged_at"`
	Diagnosis    *string    `json:"diagnosis"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
