package clinical

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/policies"
	"app/security"
	"app/support"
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

func splitName(full string) (string, string) {
	parts := strings.Fields(strings.TrimSpace(full))
	if len(parts) == 0 {
		return "Paciente", "-"
	}
	if len(parts) == 1 {
		return parts[0], "-"
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func buildAgendaQueue(r *web.Request, tenantID int64, user *models.User) []legacy.AgendaCita {
	locName := strings.TrimSpace(os.Getenv("APP_TIMEZONE"))
	if locName == "" {
		locName = "America/Mexico_City"
	}
	loc, lerr := time.LoadLocation(locName)
	if lerr != nil {
		loc = time.FixedZone("America/Mexico_City", -6*3600)
	}
	nowLocal := time.Now().In(loc)
	dayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	var doctorFilter int64
	if user != nil && strings.EqualFold(strings.TrimSpace(user.Role), "medico") {
		doctorFilter = user.ID
	}
	rawQueue, _ := legacy.ListAgendaRange(r, tenantID, dayStart.UTC(), dayStart.AddDate(0, 0, 7).UTC(), doctorFilter, 0)
	agendaQueue := make([]legacy.AgendaCita, 0, len(rawQueue))
	for _, c := range rawQueue {
		st := strings.ToLower(strings.TrimSpace(c.Estado))
		if st == "cancelada" || st == "cancelled" || st == "no_asistio" {
			continue
		}
		agendaQueue = append(agendaQueue, c)
	}
	// Prioritize waiting-room patients (llego) in FIFO arrival order, then active/scheduled.
	priority := func(c legacy.AgendaCita) int {
		switch strings.ToLower(strings.TrimSpace(c.Estado)) {
		case "en_consulta":
			return 0
		case "llego":
			return 1
		case "confirmada":
			return 2
		case "programada", "reprogramada":
			return 3
		case "fin_consulta":
			return 4
		case "completada":
			return 5
		default:
			return 6
		}
	}
	for i := 1; i < len(agendaQueue); i++ {
		for j := i; j > 0; j-- {
			a, b := agendaQueue[j-1], agendaQueue[j]
			pa, pb := priority(a), priority(b)
			swap := pb < pa
			if pa == pb && pa == 1 && a.LlegoEn != nil && b.LlegoEn != nil {
				swap = b.LlegoEn.Before(*a.LlegoEn)
			}
			if !swap {
				break
			}
			agendaQueue[j-1], agendaQueue[j] = b, a
		}
	}
	if _, inSupport := support.FromContext(r); inSupport {
		maskedMotivo := "Protegido en modo soporte"
		for i := range agendaQueue {
			if agendaQueue[i].ProspectoNom != nil {
				m := support.MaskName(*agendaQueue[i].ProspectoNom)
				agendaQueue[i].ProspectoNom = &m
			}
			agendaQueue[i].Motivo = &maskedMotivo
		}
	}
	return agendaQueue
}

func Consultations(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	agendaQueue := buildAgendaQueue(r, tenant.ID, user)
	return inertia.Render("Clinical/Consultations", inertia.Props{
		"agenda_queue": agendaQueue,
		"timezone":     "America/Mexico_City",
	})
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	page := legacy.ParsePageParams(r.URL.Query())

	patients, patMeta, err := legacy.ListPatientsPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}
	notes, noteMeta, err := legacy.ListClinicalNotesPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}
	labs, err := legacy.ListLabOrders(r, tenant.ID, "", page.PerPage)
	if err != nil {
		return web.Fail(err)
	}
	admissions, err := legacy.ListHospitalAdmissions(r, tenant.ID, "", page.PerPage)
	if err != nil {
		return web.Fail(err)
	}

	// Build doctor's upcoming consultation queue from Agenda (today 00:00 local -> +7 days).
	locName := strings.TrimSpace(os.Getenv("APP_TIMEZONE"))
	if locName == "" {
		locName = "America/Mexico_City"
	}
	loc, lerr := time.LoadLocation(locName)
	if lerr != nil {
		loc = time.FixedZone("America/Mexico_City", -6*3600)
	}
	nowLocal := time.Now().In(loc)
	dayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	var doctorFilter int64
	if user != nil && strings.EqualFold(strings.TrimSpace(user.Role), "medico") {
		doctorFilter = user.ID
	}
	rawQueue, _ := legacy.ListAgendaRange(r, tenant.ID, dayStart.UTC(), dayStart.AddDate(0, 0, 7).UTC(), doctorFilter, 0)
	agendaQueue := make([]legacy.AgendaCita, 0, len(rawQueue))
	for _, c := range rawQueue {
		st := strings.ToLower(strings.TrimSpace(c.Estado))
		if st == "cancelada" || st == "cancelled" || st == "no_asistio" {
			continue
		}
		agendaQueue = append(agendaQueue, c)
	}
	// Prioritize waiting-room patients (llego) in FIFO arrival order, then active/scheduled.
	priority := func(c legacy.AgendaCita) int {
		switch strings.ToLower(strings.TrimSpace(c.Estado)) {
		case "en_consulta":
			return 0
		case "llego":
			return 1
		case "confirmada":
			return 2
		case "programada", "reprogramada":
			return 3
		case "fin_consulta":
			return 4
		case "completada":
			return 5
		default:
			return 6
		}
	}
	for i := 1; i < len(agendaQueue); i++ {
		for j := i; j > 0; j-- {
			a, b := agendaQueue[j-1], agendaQueue[j]
			pa, pb := priority(a), priority(b)
			swap := pb < pa
			if pa == pb && pa == 1 && a.LlegoEn != nil && b.LlegoEn != nil {
				swap = b.LlegoEn.Before(*a.LlegoEn)
			}
			if !swap {
				break
			}
			agendaQueue[j-1], agendaQueue[j] = b, a
		}
	}

	if _, inSupport := support.FromContext(r); inSupport {
		maskedMotivo := "Protegido en modo soporte"
		for i := range patients {
			patients[i].Nombres = support.MaskName(patients[i].Nombres)
			if patients[i].Apellidos != nil {
				m := support.MaskName(*patients[i].Apellidos)
				patients[i].Apellidos = &m
			}
			patients[i].Telefono = support.MaskPhone(patients[i].Telefono)
			patients[i].CodigoPostal = nil
		}
		for i := range notes {
			notes[i].Contenido = "[Contenido clínico enmascarado en modo soporte — abre el expediente con motivo NOM-004/024]"
		}
		for i := range agendaQueue {
			if agendaQueue[i].ProspectoNom != nil {
				m := support.MaskName(*agendaQueue[i].ProspectoNom)
				agendaQueue[i].ProspectoNom = &m
			}
			agendaQueue[i].Motivo = &maskedMotivo
		}
	}

	return inertia.Render("Clinical/Index", inertia.Props{
		"patients":     patients,
		"notes":        notes,
		"labOrders":    labs,
		"admissions":   admissions,
		"agenda_queue": agendaQueue,
		"pagination": map[string]any{
			"patients": patMeta,
			"notes":    noteMeta,
		},
	})
}

func StorePatient(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StorePatientInput]()
	if err != nil {
		return web.Fail(err)
	}

	nombres, apellidos := splitName(form.FullName)
	birth := derefStr(form.BirthDate)
	if birth == "" {
		birth = "1990-01-01"
	}
	sex := strings.ToUpper(derefStr(form.Sex))
	if sex != "M" && sex != "F" && sex != "O" {
		sex = "O"
	}

	pat, err := legacy.CreatePatient(r, tenant.ID, legacy.CreatePatientInput{
		Nombres:         nombres,
		Apellidos:       apellidos,
		FechaNacimiento: birth,
		Sexo:            sex,
		CURP:            derefStr(form.CURP),
		Telefono:        derefStr(form.Phone),
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "patient.created", "salud.pacientes", pat.ID, map[string]any{"nombres": pat.Nombres})
	return web.RedirectRoute("clinical.index").With("status", "Paciente registrado en omnia_medical.")
}

func StoreNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreNoteInput]()
	if err != nil {
		return web.Fail(err)
	}

	note, err := legacy.CreateClinicalNote(r, tenant.ID, user.ID, legacy.CreateNoteInput{
		PacienteID: form.PatientID,
		TipoNota:   form.NoteType,
		Contenido:  form.Content,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.created", "salud.notas_clinicas", note.ID, map[string]any{"tipo_nota": note.TipoNota})
	return web.RedirectRoute("clinical.index").With("status", "Nota clínica guardada como borrador.")
}

func UpdateNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("note")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	existing, err := legacy.GetClinicalNote(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if existing.FirmadaEn != nil || existing.Estado == "firmada" || existing.Estado == "firmado" {
		return web.JSON(map[string]string{"message": legacy.ErrNoteAlreadySigned.Error()}).WithStatus(http.StatusConflict)
	}
	if err := auth.Authorize(r, policies.UpdateClinicalNote(existing)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NoteContentInput]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := legacy.UpdateDraftClinicalNote(r, tenant.ID, id, form.Content); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrNoteAlreadySigned) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("clinical.index").With("status", "Borrador actualizado.")
}

func SignNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("note")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	existing, err := legacy.GetClinicalNote(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if existing.FirmadaEn != nil || existing.Estado == "firmada" || existing.Estado == "firmado" {
		return web.JSON(map[string]string{"message": legacy.ErrNoteAlreadySigned.Error()}).WithStatus(http.StatusConflict)
	}
	if err := auth.Authorize(r, policies.SignClinicalNote(existing)); err != nil {
		return web.Fail(err)
	}

	note, err := legacy.SignClinicalNote(r, tenant.ID, id, user.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrNoteAlreadySigned) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.signed", "salud.notas_clinicas", note.ID, map[string]any{"version": note.Version})
	return web.RedirectRoute("clinical.index").With("status", "Nota clínica firmada e inmutable (SHA-256).")
}

func AmendNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("note")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	existing, err := legacy.GetClinicalNote(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if existing.FirmadaEn == nil && existing.Estado != "firmada" && existing.Estado != "firmado" {
		return web.JSON(map[string]string{"message": legacy.ErrNoteNotSigned.Error()}).WithStatus(http.StatusConflict)
	}
	if err := auth.Authorize(r, policies.AmendClinicalNote(existing)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NoteContentInput]()
	if err != nil {
		return web.Fail(err)
	}

	am, err := legacy.AmendSignedNote(r, tenant.ID, id, user.ID, "Enmienda clínica", form.Content)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrNoteNotSigned) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "clinical_note.amended", "salud.enmiendas_clinicas", am.ID, map[string]any{"nota_id": id})
	return web.RedirectRoute("clinical.index").With("status", "Enmienda registrada sobre nota firmada.")
}

func StoreLabOrder(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreLabInput]()
	if err != nil {
		return web.Fail(err)
	}

	order, err := legacy.CreateLabOrder(r, tenant.ID, user.ID, legacy.CreateLabOrderInput{
		PacienteID:           form.PatientID,
		Prioridad:            "normal",
		IndicacionesClinicas: form.StudyCode + " - " + form.StudyName,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "lab_order.created", "salud.lab_ordenes", order.ID, map[string]any{"folio": order.Folio})
	return web.RedirectRoute("clinical.index").With("status", "Orden de laboratorio creada.")
}

func StoreAdmission(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreAdmissionInput]()
	if err != nil {
		return web.Fail(err)
	}

	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.CamasHospLimit >= 0 && capInfo.CamasHospUsed >= capInfo.CamasHospLimit {
		return web.Invalid("bed_code", "Límite de camas de hospitalización alcanzado. Agrega un paquete add-on de camas (3, 6 o 10).")
	}

	bed, err := legacy.CreateHospitalBed(r, tenant.ID, legacy.CreateHospitalBedInput{
		Area:   "Hospitalización",
		Codigo: form.BedCode,
	})
	if err != nil {
		return web.Fail(err)
	}

	adm, err := legacy.AdmitHospitalPatient(r, tenant.ID, legacy.CreateHospitalAdmissionInput{
		PacienteID: form.PatientID,
		CamaID:     bed.ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "hospital.admitted", "public.hospital_admisiones", adm.ID, map[string]any{"cama_id": bed.ID})
	return web.RedirectRoute("clinical.index").With("status", "Ingreso hospitalario registrado.")
}
