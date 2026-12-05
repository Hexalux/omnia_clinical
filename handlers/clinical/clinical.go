package clinical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/tenancy"
)

type StorePatientInput struct {
	FullName  string  `json:"full_name"`
	CURP      *string `json:"curp"`
	BirthDate *string `json:"birth_date"`
	Sex       *string `json:"sex"`
	Phone     *string `json:"phone"`
	Allergies *string `json:"allergies"`
}

func (f *StorePatientInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(180)),
	)
}

type StoreNoteInput struct {
	PatientID int64  `json:"patient_id"`
	NoteType  string `json:"note_type"`
	Content   string `json:"content"`
}

func (f *StoreNoteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientID, rule.Required, rule.Min(1)),
		rule.Field(&f.NoteType, rule.Required, rule.Max(40)),
		rule.Field(&f.Content, rule.Required),
	)
}

type NoteContentInput struct {
	Content string `json:"content"`
}

func (f *NoteContentInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required),
	)
}

type StoreLabInput struct {
	PatientID int64  `json:"patient_id"`
	StudyCode string `json:"study_code"`
	StudyName string `json:"study_name"`
}

func (f *StoreLabInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientID, rule.Required, rule.Min(1)),
		rule.Field(&f.StudyCode, rule.Required, rule.Max(40)),
		rule.Field(&f.StudyName, rule.Required, rule.Max(150)),
	)
}

type StoreAdmissionInput struct {
	PatientID int64   `json:"patient_id"`
	BedCode   string  `json:"bed_code"`
	Diagnosis *string `json:"diagnosis"`
}

func (f *StoreAdmissionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientID, rule.Required, rule.Min(1)),
		rule.Field(&f.BedCode, rule.Required, rule.Max(30)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	patients, err := model.Query[models.Patient]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	notes, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	labs, err := model.Query[models.LabOrder]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	admissions, err := model.Query[models.HospitalAdmission]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Clinical/Index", inertia.Props{
		"patients":   patients,
		"notes":      notes,
		"labOrders":  labs,
		"admissions": admissions,
	})
}

func StorePatient(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	form, err := r.Validate[StorePatientInput]()
	if err != nil {
		return web.Fail(err)
	}

	var curpEnc *string
	if form.CURP != nil && *form.CURP != "" {
		enc, err := crypt.EncryptString(r, *form.CURP)
		if err != nil {
			return web.Fail(err)
		}
		curpEnc = &enc
	}

	patient := models.Patient{
		TenantID:      tenant.ID,
		FullName:      form.FullName,
		CURPEncrypted: curpEnc,
		BirthDate:     form.BirthDate,
		Sex:           form.Sex,
		Phone:         form.Phone,
		Allergies:     form.Allergies,
	}
	if err := model.Create(r, &patient); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "patient.created", "patients", patient.ID, map[string]any{"full_name": patient.FullName})

	return web.RedirectRoute("clinical.index").With("status", "Paciente registrado en el expediente.")
}

func StoreNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreNoteInput]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Patient]().WhereEq("tenant_id", tenant.ID).WhereEq("id", form.PatientID).First(r); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	note := models.ClinicalNote{
		TenantID:     tenant.ID,
		PatientID:    form.PatientID,
		AuthorUserID: user.ID,
		NoteType:     form.NoteType,
		Content:      form.Content,
		Version:      1,
	}
	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.created", "clinical_notes", note.ID, map[string]any{"patient_id": note.PatientID})

	return web.RedirectRoute("clinical.index").With("status", "Borrador de nota clínica guardado.")
}

func UpdateNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("note")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[NoteContentInput]()
	if err != nil {
		return web.Fail(err)
	}

	note, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).WhereEq("id", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	// Critical clinical rule: signed notes are strictly immutable.
	if note.IsSigned() {
		return web.JSON(map[string]string{
			"error": "Las notas clínicas firmadas son inmutables; crea una enmienda versionada.",
		}).WithStatus(http.StatusConflict)
	}

	if err := model.Update(r, &note, db.Values{"content": form.Content}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("clinical.index").With("status", "Borrador actualizado.")
}

func SignNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("note")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	note, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).WhereEq("id", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if note.IsSigned() {
		return web.JSON(map[string]string{"error": "La nota ya se encuentra firmada."}).WithStatus(http.StatusConflict)
	}

	now := time.Now().UTC()
	payload := fmt.Sprintf("%d|%d|%d|%d|%s|%s", tenant.ID, note.PatientID, note.ID, user.ID, now.Format(time.RFC3339Nano), note.Content)
	sum := sha256.Sum256([]byte(payload))
	sig := hex.EncodeToString(sum[:])

	if err := model.Update(r, &note, db.Values{
		"signed_at":      now,
		"signature_hash": sig,
	}); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.signed", "clinical_notes", note.ID, map[string]any{"signature_hash": sig})

	return web.RedirectRoute("clinical.index").With("status", "Nota clínica firmada e inmutable.")
}

func AmendNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("note")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[NoteContentInput]()
	if err != nil {
		return web.Fail(err)
	}

	orig, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).WhereEq("id", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if !orig.IsSigned() {
		return web.Invalid("content", "Solo se pueden crear enmiendas sobre notas ya firmadas.")
	}

	origID := orig.ID
	amendment := models.ClinicalNote{
		TenantID:      tenant.ID,
		PatientID:     orig.PatientID,
		AuthorUserID:  user.ID,
		NoteType:      orig.NoteType,
		Content:       form.Content,
		Version:       orig.Version + 1,
		AmendmentOfID: &origID,
	}
	if err := model.Create(r, &amendment); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.amended", "clinical_notes", amendment.ID, map[string]any{
		"amendment_of_id": orig.ID,
		"version":         amendment.Version,
	})

	return web.RedirectRoute("clinical.index").With("status", "Enmienda clínica versionada creada.")
}

func StoreLabOrder(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreLabInput]()
	if err != nil {
		return web.Fail(err)
	}

	order := models.LabOrder{
		TenantID:  tenant.ID,
		PatientID: form.PatientID,
		StudyCode: form.StudyCode,
		StudyName: form.StudyName,
		Status:    "ordered",
	}
	if err := model.Create(r, &order); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "lab_order.created", "lab_orders", order.ID, map[string]any{"study_code": order.StudyCode})

	return web.RedirectRoute("clinical.index").With("status", "Orden de laboratorio registrada.")
}

func StoreAdmission(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreAdmissionInput]()
	if err != nil {
		return web.Fail(err)
	}

	adm := models.HospitalAdmission{
		TenantID:   tenant.ID,
		PatientID:  form.PatientID,
		BedCode:    form.BedCode,
		Status:     "admitted",
		AdmittedAt: time.Now().UTC(),
		Diagnosis:  form.Diagnosis,
	}
	if err := model.Create(r, &adm); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "hospital.admitted", "hospital_admissions", adm.ID, map[string]any{"bed_code": adm.BedCode})

	return web.RedirectRoute("clinical.index").With("status", "Ingreso hospitalario registrado.")
}
