package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

const DefaultContingenciasClause = "Autorizo al personal de salud para la atención de contingencias y urgencias derivadas del acto médico autorizado, atendiendo al principio de libertad prescriptiva (NOM-004-SSA3-2012, numeral 10.1.1.7). Manifiesto que he recibido información clara, suficiente y sin abreviaturas, que mis dudas fueron resueltas y que conservo el derecho de revocar este consentimiento por escrito en cualquier momento antes de la realización del acto médico."

type InformedConsentTemplate struct {
	Key                 string `json:"key"`
	Title               string `json:"title"`
	MandatoryNOM004     bool   `json:"mandatory_nom004"`
	NormaRef            string `json:"norma_ref"`
	DefaultActo         string `json:"default_acto"`
	DefaultBeneficios   string `json:"default_beneficios"`
	DefaultRiesgos      string `json:"default_riesgos"`
	DefaultAlternativas string `json:"default_alternativas"`
	ContingenciasClause string `json:"contingencias_clause"`
}

var informedConsentTemplateOrder = []string{
	"ingreso_hospitalario",
	"cirugia_mayor",
	"anestesia",
	"salpingoclasia_vasectomia",
	"donacion_trasplantes",
	"investigacion_clinica",
	"necropsia_hospitalaria",
	"alto_riesgo",
	"mutilacion",
	"universal",
}

var InformedConsentTemplates = map[string]InformedConsentTemplate{
	"ingreso_hospitalario": {
		Key:                 "ingreso_hospitalario",
		Title:               "Carta de Consentimiento Informado para Ingreso Hospitalario",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (Numeral 10.1.2.1)",
		DefaultActo:         "Ingreso hospitalario para vigilancia médica continua, estudios diagnósticos, administración de medicamentos y cuidados de enfermería.",
		DefaultBeneficios:   "Monitorización clínica continua, estabilización oportuna y tratamiento integral multidisciplinario de la condición actual.",
		DefaultRiesgos:      "Infecciones asociadas a la atención de la salud, reacciones adversas a medicamentos o venopunciones, flebitis, caídas y complicaciones propias de la evolución de la enfermedad de base.",
		DefaultAlternativas: "Manejo ambulatorio con seguimiento estrecho en consulta externa, asumiendo los riesgos de no contar con vigilancia hospitalaria continua.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"cirugia_mayor": {
		Key:                 "cirugia_mayor",
		Title:               "Carta de Consentimiento Informado para Procedimiento de Cirugía Mayor",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (Numeral 10.1.2.2)",
		DefaultActo:         "Intervención quirúrgica mayor (especificar procedimiento quirúrgico completo sin abreviaturas y sitio anatómico).",
		DefaultBeneficios:   "Resolución, corrección o control quirúrgico de la patología diagnosticada, buscando mejorar el pronóstico y la calidad de vida.",
		DefaultRiesgos:      "Sangrado o hemorragia con posibilidad de transfusión, infección de sitio quirúrgico, lesión a órganos o estructuras vecinas, tromboembolismo, dehiscencia de herida, cicatrización anómala, necesidad de reintervención y riesgo vital.",
		DefaultAlternativas: "Tratamiento médico conservador o diferimiento quirúrgico, con los riesgos propios de progresión del padecimiento.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"anestesia": {
		Key:                 "anestesia",
		Title:               "Carta de Consentimiento Informado para Anestesia General o Regional",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (10.1.2.3) / NOM-006-SSA3-2011",
		DefaultActo:         "Administración de anestesia general, regional o sedación profunda y vigilancia anestésica continua durante el procedimiento programado.",
		DefaultBeneficios:   "Control del dolor, relajación y seguridad hemodinámica/respiratoria que permiten realizar el procedimiento diagnóstico o quirúrgico en condiciones óptimas.",
		DefaultRiesgos:      "Náusea o vómito postoperatorio, hipotensión, reacciones alérgicas a fármacos, cefalea postpunción, lesión dental o de vía aérea, broncoaspiración, arritmias, lesión neurológica transitoria o permanente y paro cardiorrespiratorio.",
		DefaultAlternativas: "Técnica anestésica alterna (local, bloqueo regional o general) según valoración preanestésica y condiciones clínicas.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"salpingoclasia_vasectomia": {
		Key:                 "salpingoclasia_vasectomia",
		Title:               "Carta de Consentimiento Informado para Salpingoclasia o Vasectomía",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (10.1.2.4) / NOM-005-SSA-2026",
		DefaultActo:         "Procedimiento quirúrgico anticonceptivo permanente (oclusión tubaria bilateral / salpingoclasia o vasectomía sin bisturí), tras consejería voluntaria e informada.",
		DefaultBeneficios:   "Método anticonceptivo permanente de muy alta eficacia que no interfiere con la función hormonal ni sexual.",
		DefaultRiesgos:      "Dolor local, hematoma, infección de herida, sangrado, granuloma espermático (en vasectomía), embarazo ectópico o recanalización espontánea excepcional; carácter permanente del procedimiento.",
		DefaultAlternativas: "Métodos anticonceptivos temporales reversibles de larga duración (DIU, implante subdérmico), hormonales o de barrera conforme a NOM-005-SSA-2026.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"donacion_trasplantes": {
		Key:                 "donacion_trasplantes",
		Title:               "Carta de Consentimiento Informado para Donación de Órganos, Tejidos y Trasplantes",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (10.1.2.5) / Ley General de Salud Título XIV",
		DefaultActo:         "Donación voluntaria y altruista o recepción de trasplante de órgano/tejido (especificar órgano o tejido, modalidad y protocolo).",
		DefaultBeneficios:   "Restauración de la función orgánica vital o mejora sustancial de la sobrevida y calidad de vida del receptor, conforme a los protocolos del CENATRA.",
		DefaultRiesgos:      "Riesgos quirúrgicos y anestésicos, hemorragia, infección, rechazo agudo o crónico del injerto, efectos adversos de inmunosupresión y falla primaria del injerto.",
		DefaultAlternativas: "Terapias de soporte sustitutivo (ej. diálisis o manejo médico paliativo) o espera de donador alterno según disponibilidad.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"investigacion_clinica": {
		Key:                 "investigacion_clinica",
		Title:               "Carta de Consentimiento Informado para Investigación Clínica en Seres Humanos",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (10.1.2.6) / NOM-012-SSA3-2012",
		DefaultActo:         "Participación voluntaria en protocolo de investigación clínica aprobado por los Comités de Ética en Investigación e Investigación (especificar título y clave del protocolo).",
		DefaultBeneficios:   "Contribución al conocimiento científico y potencial beneficio clínico directo o indirecto bajo seguimiento médico estrecho sin costo adicional por el protocolo.",
		DefaultRiesgos:      "Eventos adversos conocidos o imprevistos del medicamento, dispositivo o intervención en estudio, molestias por toma de muestras y visitas de seguimiento.",
		DefaultAlternativas: "Recibir el tratamiento médico estándar habitual fuera del estudio; el retiro voluntario en cualquier momento no afectará la atención médica.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"necropsia_hospitalaria": {
		Key:                 "necropsia_hospitalaria",
		Title:               "Carta de Consentimiento Informado para Necropsia Hospitalaria",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (10.1.2.7) / Ley General de Salud Art. 350 Bis-2",
		DefaultActo:         "Autorización para la realización de necropsia clínica hospitalaria con fines diagnósticos, de correlación anatomoclínica y enseñanza médica, respetando la dignidad del cuerpo.",
		DefaultBeneficios:   "Esclarecimiento preciso de las causas de defunción, identificación de padecimientos hereditarios o relevantes para la familia y mejora de la calidad médica.",
		DefaultRiesgos:      "Incisiones propias del procedimiento anatomopatológico con reconstrucción respetuosa posterior; posible retraso breve en la entrega del cuerpo.",
		DefaultAlternativas: "No autorizar la necropsia hospitalaria (salvo en los casos en que sea ordenada por autoridad ministerial o sanitaria).",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"alto_riesgo": {
		Key:                 "alto_riesgo",
		Title:               "Carta de Consentimiento Informado para Procedimiento Diagnóstico o Terapéutico de Alto Riesgo",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (Numeral 10.1.2.8)",
		DefaultActo:         "Procedimiento diagnóstico o terapéutico invasivo o de alto riesgo (especificar: endoscopia, cateterismo, biopsia, transfusión, quimioterapia, hemodiálisis, etc.).",
		DefaultBeneficios:   "Obtención de diagnóstico definitivo o aplicación de terapia especializada indispensable para el manejo oportuno del padecimiento.",
		DefaultRiesgos:      "Sangrado, perforación o lesión de tejidos, infección, reacciones alérgicas o adversas graves al medio de contraste o medicamentos, descompensación cardiovascular y requerimiento de cirugía de urgencia.",
		DefaultAlternativas: "Estudios no invasivos de menor sensibilidad diagnóstica o tratamiento conservador alternativo.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"mutilacion": {
		Key:                 "mutilacion",
		Title:               "Carta de Consentimiento Informado para Procedimiento que Entrañe Mutilación",
		MandatoryNOM004:     true,
		NormaRef:            "NOM-004-SSA3-2012 (Numeral 10.1.2.9)",
		DefaultActo:         "Procedimiento quirúrgico resectivo o amputación (especificar nivel anatómico exacto, lateralidad e indicación médica sin abreviaturas).",
		DefaultBeneficios:   "Control de infección grave, isquemia irreversible, tumoración o daño tisular irreparable con el objetivo de preservar la vida y la funcionalidad remanente.",
		DefaultRiesgos:      "Pérdida anatómica definitiva, sangrado, infección de muñón o lecho quirúrgico, dolor neuropático o de miembro fantasma, trombosis, necesidad de revisión quirúrgica y requerimiento de rehabilitación física y psicológica.",
		DefaultAlternativas: "Manejo conservador o paliativo cuando es clínicamente viable, con alto riesgo de sepsis, progresión tumoral o compromiso vital.",
		ContingenciasClause: DefaultContingenciasClause,
	},
	"universal": {
		Key:                 "universal",
		Title:               "Carta de Consentimiento Informado Universal (Procedimiento Ambulatorio / Consultorio)",
		MandatoryNOM004:     false,
		NormaRef:            "NOM-004-SSA3-2012 (Numeral 10.1)",
		DefaultActo:         "Procedimiento médico, diagnóstico, terapéutico o estético ambulatorio (especificar detalladamente el acto a realizar).",
		DefaultBeneficios:   "Atención oportuna, diagnóstico o tratamiento específico en modalidad ambulatoria con recuperación rápida.",
		DefaultRiesgos:      "Dolor transitorio, inflamación local, hematoma, infección leve, reacción alérgica a medicamentos o insumos y respuesta clínica variable.",
		DefaultAlternativas: "Observación clínica, tratamiento farmacológico alterno o diferimiento del procedimiento.",
		ContingenciasClause: DefaultContingenciasClause,
	},
}

func ListInformedConsentTemplates() []InformedConsentTemplate {
	out := make([]InformedConsentTemplate, 0, len(informedConsentTemplateOrder))
	for _, k := range informedConsentTemplateOrder {
		if tpl, ok := InformedConsentTemplates[k]; ok {
			out = append(out, tpl)
		}
	}
	return out
}

type InformedConsentRecord struct {
	ID                           int64      `json:"id" db:"id"`
	TenantID                     int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID                   int64      `json:"paciente_id" db:"paciente_id"`
	AuthorUserID                 *int64     `json:"author_user_id" db:"author_user_id"`
	Folio                        string     `json:"folio" db:"folio"`
	TemplateKey                  string     `json:"template_key" db:"template_key"`
	Titulo                       string     `json:"titulo" db:"titulo"`
	NormaRef                     string     `json:"norma_ref" db:"norma_ref"`
	ClinicaNombre                string     `json:"clinica_nombre" db:"clinica_nombre"`
	CLUES                        *string    `json:"clues" db:"clues"`
	LugarEmision                 string     `json:"lugar_emision" db:"lugar_emision"`
	PacienteNombre               string     `json:"paciente_nombre" db:"paciente_nombre"`
	PacienteFechaNacimiento      *string    `json:"paciente_fecha_nacimiento" db:"paciente_fecha_nacimiento"`
	PacienteSexo                 *string    `json:"paciente_sexo" db:"paciente_sexo"`
	MedicoNombre                 string     `json:"medico_nombre" db:"medico_nombre"`
	MedicoCedula                 *string    `json:"medico_cedula" db:"medico_cedula"`
	ActoAutorizado               string     `json:"acto_autorizado" db:"acto_autorizado"`
	RiesgosEsperados             string     `json:"riesgos_esperados" db:"riesgos_esperados"`
	BeneficiosEsperados          string     `json:"beneficios_esperados" db:"beneficios_esperados"`
	Alternativas                 *string    `json:"alternativas" db:"alternativas"`
	ClausulaContingencias        string     `json:"clausula_contingencias" db:"clausula_contingencias"`
	NotasAdicionales             *string    `json:"notas_adicionales" db:"notas_adicionales"`
	RepresentanteLegalNombre     *string    `json:"representante_legal_nombre" db:"representante_legal_nombre"`
	RepresentanteLegalParentesco *string    `json:"representante_legal_parentesco" db:"representante_legal_parentesco"`
	Testigo1Nombre               string     `json:"testigo_1_nombre" db:"testigo_1_nombre"`
	Testigo2Nombre               string     `json:"testigo_2_nombre" db:"testigo_2_nombre"`
	Estado                       string     `json:"estado" db:"estado"`
	SignedByName                 *string    `json:"signed_by_name" db:"signed_by_name"`
	SignatureImagePath           *string    `json:"signature_image_path" db:"signature_image_path"`
	SignatureIP                  *string    `json:"signature_ip" db:"signature_ip"`
	SignatureHash                *string    `json:"signature_hash" db:"signature_hash"`
	FirmadoEn                    *time.Time `json:"firmado_en" db:"firmado_en"`
	RevocadoEn                   *time.Time `json:"revocado_en" db:"revocado_en"`
	RevocadoPorNombre            *string    `json:"revocado_por_nombre" db:"revocado_por_nombre"`
	RevocacionMotivo             *string    `json:"revocacion_motivo" db:"revocacion_motivo"`
	RevocacionHash               *string    `json:"revocacion_hash" db:"revocacion_hash"`
	CreatedAt                    time.Time  `json:"created_at" db:"created_at"`
}

type CreateInformedConsentInput struct {
	TenantID                     int64
	PacienteID                   int64
	AuthorUserID                 int64
	TemplateKey                  string
	ClinicaNombre                string
	CLUES                        string
	LugarEmision                 string
	PacienteNombre               string
	PacienteFechaNacimiento      string
	PacienteSexo                 string
	MedicoNombre                 string
	MedicoCedula                 string
	ActoAutorizado               string
	RiesgosEsperados             string
	BeneficiosEsperados          string
	Alternativas                 string
	ClausulaContingencias        string
	NotasAdicionales             string
	RepresentanteLegalNombre     string
	RepresentanteLegalParentesco string
	Testigo1Nombre               string
	Testigo2Nombre               string
	SignedByName                 string
	SignatureDataURL             string
	SignatureIP                  string
	BaseStorageDir               string
}

func generateConsentFolio() string {
	// 48 random bits per day keep folios unique across clinics; the column is unique platform-wide.
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("CI-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:])))
}

func CreateInformedConsent(ctx context.Context, in CreateInformedConsentInput) (InformedConsentRecord, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 {
		return InformedConsentRecord{}, errors.New("selecciona un paciente válido")
	}
	key := strings.ToLower(strings.TrimSpace(in.TemplateKey))
	tpl, ok := InformedConsentTemplates[key]
	if !ok {
		return InformedConsentRecord{}, fmt.Errorf("plantilla de consentimiento no soportada: %s", key)
	}
	acto := strings.TrimSpace(in.ActoAutorizado)
	riesgos := strings.TrimSpace(in.RiesgosEsperados)
	beneficios := strings.TrimSpace(in.BeneficiosEsperados)
	if acto == "" || riesgos == "" || beneficios == "" {
		return InformedConsentRecord{}, errors.New("acto autorizado, riesgos y beneficios esperados son obligatorios conforme a NOM-004")
	}
	if strings.Contains(strings.ToLower(tpl.DefaultActo), "especificar") && strings.EqualFold(acto, strings.TrimSpace(tpl.DefaultActo)) {
		return InformedConsentRecord{}, errors.New("describe el procedimiento específico autorizado; el texto de la plantilla es solo una guía")
	}
	t1 := strings.TrimSpace(in.Testigo1Nombre)
	t2 := strings.TrimSpace(in.Testigo2Nombre)
	if t1 == "" || t2 == "" {
		return InformedConsentRecord{}, errors.New("el nombre completo de dos testigos es obligatorio conforme a NOM-004 (numeral 10.1.1.10)")
	}
	lugar := strings.TrimSpace(in.LugarEmision)
	if lugar == "" {
		lugar = "México"
	}
	clausula := strings.TrimSpace(in.ClausulaContingencias)
	if clausula == "" {
		clausula = tpl.ContingenciasClause
	}
	clinica := strings.TrimSpace(in.ClinicaNombre)
	if clinica == "" {
		clinica = "Omnia Clinical"
	}
	pacienteNombre := strings.TrimSpace(in.PacienteNombre)
	if pacienteNombre == "" {
		pacienteNombre = fmt.Sprintf("Paciente #%d", in.PacienteID)
	}
	medicoNombre := strings.TrimSpace(in.MedicoNombre)
	if medicoNombre == "" {
		medicoNombre = "Médico Tratante"
	}

	var sigBytes []byte
	hasSig := strings.TrimSpace(in.SignatureDataURL) != ""
	if hasSig {
		var verr error
		sigBytes, verr = ValidateHandwrittenSignatureDataURL(in.SignatureDataURL)
		if verr != nil {
			return InformedConsentRecord{}, verr
		}
	}

	folio := generateConsentFolio()
	now := time.Now().UTC()
	estado := "borrador"
	var sigPath, sigHash, signedBy *string
	var firmadoEn *time.Time

	if hasSig {
		baseDir := strings.TrimSpace(in.BaseStorageDir)
		if baseDir == "" {
			baseDir = filepath.Join("storage", "clinical")
		}
		dir := filepath.Join(baseDir, strconv.FormatInt(in.TenantID, 10), strconv.FormatInt(in.PacienteID, 10))
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return InformedConsentRecord{}, err
		}
		fullPath := filepath.Join(dir, "ci-"+uuid.NewString()+".png")
		if err := os.WriteFile(fullPath, sigBytes, 0o640); err != nil {
			_ = os.Remove(fullPath)
			return InformedConsentRecord{}, err
		}
		p := filepath.ToSlash(fullPath)
		sigPath = &p

		signer := resolveConsentSigner(in.SignedByName, in.RepresentanteLegalNombre, pacienteNombre)
		signedBy = &signer
		h := computeConsentSignatureHash(consentSealInput{
			Folio:                        folio,
			TenantID:                     in.TenantID,
			PacienteID:                   in.PacienteID,
			TemplateKey:                  tpl.Key,
			Titulo:                       tpl.Title,
			NormaRef:                     tpl.NormaRef,
			ClinicaNombre:                clinica,
			CLUES:                        strings.TrimSpace(in.CLUES),
			LugarEmision:                 lugar,
			PacienteNombre:               pacienteNombre,
			PacienteFechaNacimiento:      strings.TrimSpace(in.PacienteFechaNacimiento),
			PacienteSexo:                 strings.TrimSpace(in.PacienteSexo),
			MedicoNombre:                 medicoNombre,
			MedicoCedula:                 strings.TrimSpace(in.MedicoCedula),
			ActoAutorizado:               acto,
			BeneficiosEsperados:          beneficios,
			RiesgosEsperados:             riesgos,
			Alternativas:                 strings.TrimSpace(in.Alternativas),
			ClausulaContingencias:        clausula,
			NotasAdicionales:             strings.TrimSpace(in.NotasAdicionales),
			RepresentanteLegalNombre:     strings.TrimSpace(in.RepresentanteLegalNombre),
			RepresentanteLegalParentesco: strings.TrimSpace(in.RepresentanteLegalParentesco),
			Testigo1Nombre:               t1,
			Testigo2Nombre:               t2,
			SignedByName:                 signer,
		}, sigBytes)
		sigHash = &h
		estado = "firma_paciente"
		firmadoEn = &now
	}

	var authorID *int64
	if in.AuthorUserID > 0 {
		id := in.AuthorUserID
		authorID = &id
	}

	var rec InformedConsentRecord
	err := legacy.WithTenantTx(ctx, in.TenantID, func(txCtx context.Context) error {
		var qerr error
		rec, qerr = db.SelectOne[InformedConsentRecord](txCtx,
			`insert into public.informed_consents
			 (tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			  clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			  medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			  alternativas, clausula_contingencias, notas_adicionales,
			  representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			  estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			  created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 returning id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			           clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			           medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			           alternativas, clausula_contingencias, notas_adicionales,
			           representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			           estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			           revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at`,
			in.TenantID, in.PacienteID, authorID, folio, tpl.Key, tpl.Title, tpl.NormaRef,
			clinica, nullIfEmpty(in.CLUES), lugar, pacienteNombre, nullIfEmpty(in.PacienteFechaNacimiento), nullIfEmpty(in.PacienteSexo),
			medicoNombre, nullIfEmpty(in.MedicoCedula), acto, riesgos, beneficios,
			nullIfEmpty(in.Alternativas), clausula, nullIfEmpty(in.NotasAdicionales),
			nullIfEmpty(in.RepresentanteLegalNombre), nullIfEmpty(in.RepresentanteLegalParentesco), t1, t2,
			estado, signedBy, sigPath, nullIfEmpty(in.SignatureIP), sigHash, firmadoEn,
			now, now,
		)
		return qerr
	})
	if err != nil {
		if sigPath != nil {
			_ = os.Remove(*sigPath)
		}
		return InformedConsentRecord{}, err
	}

	_ = security.RecordAudit(ctx, "expediente.informed_consent_created", "public.informed_consents", rec.ID, map[string]any{
		"tenant_id":    in.TenantID,
		"paciente_id":  in.PacienteID,
		"folio":        rec.Folio,
		"template_key": rec.TemplateKey,
		"estado":       rec.Estado,
	})
	return rec, nil
}

func SignInformedConsentHandwritten(ctx context.Context, tenantID, consentID int64, signerName, dataURL, ip, baseDir string) (InformedConsentRecord, error) {
	rec, err := FindInformedConsentForTenant(ctx, tenantID, consentID)
	if err != nil {
		return InformedConsentRecord{}, errors.New("carta de consentimiento no encontrada")
	}
	if rec.Estado != "borrador" {
		return InformedConsentRecord{}, errors.New("solo las cartas en borrador pueden capturar firma del paciente; los documentos firmados son inmutables conforme a NOM-004/NOM-024")
	}
	sigBytes, err := ValidateHandwrittenSignatureDataURL(dataURL)
	if err != nil {
		return InformedConsentRecord{}, err
	}

	if strings.TrimSpace(baseDir) == "" {
		baseDir = filepath.Join("storage", "clinical")
	}
	dir := filepath.Join(baseDir, strconv.FormatInt(tenantID, 10), strconv.FormatInt(rec.PacienteID, 10))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return InformedConsentRecord{}, err
	}
	fullPath := filepath.Join(dir, "ci-"+uuid.NewString()+".png")
	if err := os.WriteFile(fullPath, sigBytes, 0o640); err != nil {
		_ = os.Remove(fullPath)
		return InformedConsentRecord{}, err
	}

	repLegal := ""
	if rec.RepresentanteLegalNombre != nil {
		repLegal = *rec.RepresentanteLegalNombre
	}
	signer := resolveConsentSigner(signerName, repLegal, rec.PacienteNombre)
	sigHash := computeConsentSignatureHash(sealInputFromRecord(rec, signer), sigBytes)
	now := time.Now().UTC()

	var updated InformedConsentRecord
	err = legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		updated, qerr = db.SelectOne[InformedConsentRecord](txCtx,
			`update public.informed_consents
			 set estado = 'firma_paciente',
			     signed_by_name = ?,
			     signature_image_path = ?,
			     signature_ip = nullif(?, ''),
			     signature_hash = ?,
			     firmado_en = ?,
			     updated_at = ?
			 where tenant_id = ? and id = ? and estado = 'borrador'
			 returning id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			           clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			           medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			           alternativas, clausula_contingencias, notas_adicionales,
			           representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			           estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			           revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at`,
			signer, filepath.ToSlash(fullPath), strings.TrimSpace(ip), sigHash, now, now, tenantID, consentID,
		)
		return qerr
	})
	if err != nil {
		_ = os.Remove(fullPath)
		return InformedConsentRecord{}, err
	}

	_ = security.RecordAudit(ctx, "expediente.informed_consent_signed", "public.informed_consents", updated.ID, map[string]any{
		"folio":  updated.Folio,
		"estado": updated.Estado,
		"sha256": sigHash,
	})
	return updated, nil
}

// CompleteInformedConsent marks a consent letter as fully completed ('firmado') once
// physician and two witness signatures (NOM-004 10.1.1.9-10) have been collected on the printed copy.
func CompleteInformedConsent(ctx context.Context, tenantID, consentID int64, confirmedByName string) (InformedConsentRecord, error) {
	now := time.Now().UTC()
	var updated InformedConsentRecord
	var transitioned bool

	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		updated, qerr = db.SelectOne[InformedConsentRecord](txCtx,
			`update public.informed_consents
			 set estado = 'firmado',
			     firmado_en = coalesce(firmado_en, ?),
			     updated_at = ?
			 where tenant_id = ? and id = ? and estado in ('borrador', 'firma_paciente')
			 returning id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			           clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			           medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			           alternativas, clausula_contingencias, notas_adicionales,
			           representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			           estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			           revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at`,
			now, now, tenantID, consentID,
		)
		if qerr == nil {
			transitioned = true
			return nil
		}
		if db.IsNotFound(qerr) {
			existing, ferr := db.SelectOne[InformedConsentRecord](txCtx,
				`select id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
				        clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
				        medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
				        alternativas, clausula_contingencias, notas_adicionales,
				        representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
				        estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
				        revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at
				 from public.informed_consents
				 where tenant_id = ? and id = ?
				 limit 1`,
				tenantID, consentID,
			)
			if ferr != nil {
				return errors.New("carta de consentimiento no encontrada")
			}
			if existing.Estado == "revocado" {
				return errors.New("una carta revocada no puede marcarse como firmada")
			}
			updated = existing
			return nil
		}
		return qerr
	})
	if err != nil {
		return InformedConsentRecord{}, err
	}
	if transitioned {
		_ = security.RecordAudit(ctx, "expediente.informed_consent_completed", "public.informed_consents", updated.ID, map[string]any{
			"folio":                  updated.Folio,
			"confirmed_by":           strings.TrimSpace(confirmedByName),
			"firmas_atestiguadas":    true,
			"firma_digital_paciente": updated.SignatureHash != nil && *updated.SignatureHash != "",
		})
	}
	return updated, nil
}

func RevokeInformedConsent(ctx context.Context, tenantID, consentID int64, revokedByName, reason string) (InformedConsentRecord, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return InformedConsentRecord{}, errors.New("indica el motivo de la revocación por escrito")
	}
	rec, err := FindInformedConsentForTenant(ctx, tenantID, consentID)
	if err != nil {
		return InformedConsentRecord{}, errors.New("carta de consentimiento no encontrada")
	}
	if rec.Estado == "revocado" {
		return rec, nil
	}
	revoker := strings.TrimSpace(revokedByName)
	if revoker == "" {
		repLegal := ""
		if rec.RepresentanteLegalNombre != nil {
			repLegal = *rec.RepresentanteLegalNombre
		}
		revoker = resolveConsentSigner("", repLegal, rec.PacienteNombre)
	}
	now := time.Now().UTC()
	h := sha256.Sum256([]byte(fmt.Sprintf("revoke|%s|%d|%s|%s|%d", rec.Folio, tenantID, revoker, reason, now.UnixNano())))
	revHash := hex.EncodeToString(h[:])

	var updated InformedConsentRecord
	var transitioned bool
	err = legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		updated, qerr = db.SelectOne[InformedConsentRecord](txCtx,
			`update public.informed_consents
			 set estado = 'revocado',
			     revocado_en = ?,
			     revocado_por_nombre = ?,
			     revocacion_motivo = ?,
			     revocacion_hash = ?,
			     updated_at = ?
			 where tenant_id = ? and id = ? and estado <> 'revocado'
			 returning id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			           clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			           medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			           alternativas, clausula_contingencias, notas_adicionales,
			           representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			           estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			           revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at`,
			now, revoker, reason, revHash, now, tenantID, consentID,
		)
		if qerr == nil {
			transitioned = true
			return nil
		}
		if db.IsNotFound(qerr) {
			existing, ferr := db.SelectOne[InformedConsentRecord](txCtx,
				`select id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
				        clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
				        medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
				        alternativas, clausula_contingencias, notas_adicionales,
				        representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
				        estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
				        revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at
				 from public.informed_consents
				 where tenant_id = ? and id = ?
				 limit 1`,
				tenantID, consentID,
			)
			if ferr != nil {
				return errors.New("carta de consentimiento no encontrada")
			}
			updated = existing
			return nil
		}
		return qerr
	})
	if err != nil {
		return InformedConsentRecord{}, err
	}

	if transitioned {
		_ = security.RecordAudit(ctx, "expediente.informed_consent_revoked", "public.informed_consents", updated.ID, map[string]any{
			"folio":          updated.Folio,
			"revocado_por":   revoker,
			"revocacion_sha": revHash,
		})
	}
	return updated, nil
}

func ListTenantInformedConsents(ctx context.Context, tenantID int64, pacienteID int64, templateKey string, searchQuery string, page int, perPage int) ([]InformedConsentRecord, int64, error) {
	if perPage <= 0 || perPage > 100 {
		perPage = 25
	}
	if page <= 0 {
		page = 1
	}
	// Bound the page before multiplying so a huge page number cannot overflow into a negative offset.
	const maxConsentPage = 1_000_000
	if page > maxConsentPage {
		page = maxConsentPage
	}
	offset := (page - 1) * perPage
	tplKey := strings.TrimSpace(templateKey)
	q := strings.TrimSpace(searchQuery)
	likeQ := "%" + q + "%"

	var items []InformedConsentRecord
	var total int64
	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		type countRow struct {
			Total int64 `db:"total"`
		}
		cnt, cerr := db.SelectOne[countRow](txCtx,
			`select count(*) as total
			 from public.informed_consents
			 where tenant_id = ?
			   and (? <= 0 or paciente_id = ?)
			   and (? = '' or template_key = ?)
			   and (? = '' or folio ilike ? or paciente_nombre ilike ? or titulo ilike ? or medico_nombre ilike ? or acto_autorizado ilike ?)`,
			tenantID, pacienteID, pacienteID, tplKey, tplKey, q, likeQ, likeQ, likeQ, likeQ, likeQ,
		)
		if cerr != nil {
			return cerr
		}
		total = cnt.Total

		var qerr error
		items, qerr = db.Select[InformedConsentRecord](txCtx,
			`select id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			        clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			        medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			        alternativas, clausula_contingencias, notas_adicionales,
			        representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			        estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			        revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at
			 from public.informed_consents
			 where tenant_id = ?
			   and (? <= 0 or paciente_id = ?)
			   and (? = '' or template_key = ?)
			   and (? = '' or folio ilike ? or paciente_nombre ilike ? or titulo ilike ? or medico_nombre ilike ? or acto_autorizado ilike ?)
			 order by created_at desc, id desc
			 limit ? offset ?`,
			tenantID, pacienteID, pacienteID, tplKey, tplKey, q, likeQ, likeQ, likeQ, likeQ, likeQ, perPage, offset,
		)
		return qerr
	})
	return items, total, err
}

func FindInformedConsentForTenant(ctx context.Context, tenantID, id int64) (InformedConsentRecord, error) {
	var rec InformedConsentRecord
	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		rec, qerr = db.SelectOne[InformedConsentRecord](txCtx,
			`select id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			        clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			        medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			        alternativas, clausula_contingencias, notas_adicionales,
			        representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			        estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			        revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at
			 from public.informed_consents
			 where tenant_id = ? and id = ?
			 limit 1`,
			tenantID, id,
		)
		return qerr
	})
	return rec, err
}

func resolveConsentSigner(explicitSigner, repLegalNombre, pacienteNombre string) string {
	if s := strings.TrimSpace(explicitSigner); s != "" {
		return s
	}
	if r := strings.TrimSpace(repLegalNombre); r != "" {
		return r
	}
	return strings.TrimSpace(pacienteNombre)
}

type consentSealInput struct {
	Version                      string `json:"version"`
	Folio                        string `json:"folio"`
	TenantID                     int64  `json:"tenant_id"`
	PacienteID                   int64  `json:"paciente_id"`
	TemplateKey                  string `json:"template_key"`
	Titulo                       string `json:"titulo"`
	NormaRef                     string `json:"norma_ref"`
	ClinicaNombre                string `json:"clinica_nombre"`
	CLUES                        string `json:"clues"`
	LugarEmision                 string `json:"lugar_emision"`
	PacienteNombre               string `json:"paciente_nombre"`
	PacienteFechaNacimiento      string `json:"paciente_fecha_nacimiento"`
	PacienteSexo                 string `json:"paciente_sexo"`
	MedicoNombre                 string `json:"medico_nombre"`
	MedicoCedula                 string `json:"medico_cedula"`
	ActoAutorizado               string `json:"acto_autorizado"`
	BeneficiosEsperados          string `json:"beneficios_esperados"`
	RiesgosEsperados             string `json:"riesgos_esperados"`
	Alternativas                 string `json:"alternativas"`
	ClausulaContingencias        string `json:"clausula_contingencias"`
	NotasAdicionales             string `json:"notas_adicionales"`
	RepresentanteLegalNombre     string `json:"representante_legal_nombre"`
	RepresentanteLegalParentesco string `json:"representante_legal_parentesco"`
	Testigo1Nombre               string `json:"testigo_1_nombre"`
	Testigo2Nombre               string `json:"testigo_2_nombre"`
	SignedByName                 string `json:"signed_by_name"`
	SignaturePNGSHA256           string `json:"signature_png_sha256"`
}

func sealInputFromRecord(rec InformedConsentRecord, signer string) consentSealInput {
	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.TrimSpace(*p)
	}
	return consentSealInput{
		Folio:                        rec.Folio,
		TenantID:                     rec.TenantID,
		PacienteID:                   rec.PacienteID,
		TemplateKey:                  rec.TemplateKey,
		Titulo:                       rec.Titulo,
		NormaRef:                     rec.NormaRef,
		ClinicaNombre:                rec.ClinicaNombre,
		CLUES:                        deref(rec.CLUES),
		LugarEmision:                 rec.LugarEmision,
		PacienteNombre:               rec.PacienteNombre,
		PacienteFechaNacimiento:      deref(rec.PacienteFechaNacimiento),
		PacienteSexo:                 deref(rec.PacienteSexo),
		MedicoNombre:                 rec.MedicoNombre,
		MedicoCedula:                 deref(rec.MedicoCedula),
		ActoAutorizado:               rec.ActoAutorizado,
		BeneficiosEsperados:          rec.BeneficiosEsperados,
		RiesgosEsperados:             rec.RiesgosEsperados,
		Alternativas:                 deref(rec.Alternativas),
		ClausulaContingencias:        rec.ClausulaContingencias,
		NotasAdicionales:             deref(rec.NotasAdicionales),
		RepresentanteLegalNombre:     deref(rec.RepresentanteLegalNombre),
		RepresentanteLegalParentesco: deref(rec.RepresentanteLegalParentesco),
		Testigo1Nombre:               rec.Testigo1Nombre,
		Testigo2Nombre:               rec.Testigo2Nombre,
		SignedByName:                 signer,
	}
}

func computeConsentSignatureHash(in consentSealInput, sigBytes []byte) string {
	pngSum := sha256.Sum256(sigBytes)
	in.Version = "nom004-seal-v1"
	in.SignaturePNGSHA256 = hex.EncodeToString(pngSum[:])
	payload, _ := json.Marshal(in)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

var informedConsentPrintTmpl = template.Must(template.New("nom004-consent").Parse(`<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8" />
<title>{{.Rec.Titulo}} — {{.Rec.Folio}}</title>
<style>
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #0f172a; margin: 28px auto; max-width: 820px; font-size: 13px; line-height: 1.55; }
  .header { border-bottom: 2px solid #0f172a; padding-bottom: 12px; margin-bottom: 16px; display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; }
  .clinic { font-size: 18px; font-weight: 700; }
  .meta { font-size: 11px; color: #475569; }
  .badge { display: inline-block; padding: 3px 8px; border-radius: 999px; font-size: 11px; font-weight: 700; text-transform: uppercase; background: #e2e8f0; color: #0f172a; }
  .badge.firma_paciente { background: #e0f2fe; color: #075985; }
  .badge.firmado { background: #d1fae5; color: #065f46; }
  .badge.revocado { background: #ffe4e6; color: #9f1239; }
  h1 { font-size: 16px; margin: 12px 0 6px; text-transform: uppercase; letter-spacing: 0.02em; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 16px; background: #f8fafc; border: 1px solid #cbd5e1; border-radius: 8px; padding: 12px; margin-bottom: 14px; }
  .section { margin-bottom: 12px; }
  .section-title { font-weight: 700; font-size: 12px; text-transform: uppercase; color: #334155; margin-bottom: 4px; }
  .box { border: 1px solid #cbd5e1; border-radius: 8px; padding: 10px 12px; background: #fff; white-space: pre-wrap; }
  .sigs { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 24px; }
  .sig-box { border: 1px solid #cbd5e1; border-radius: 8px; padding: 12px; min-height: 110px; display: flex; flex-direction: column; justify-content: space-between; }
  .sig-img { max-height: 70px; max-width: 240px; object-fit: contain; margin: 4px 0; }
  .sig-line { border-top: 1px solid #334155; margin-top: 34px; padding-top: 6px; font-size: 12px; }
  .revocation { margin-top: 20px; border: 2px solid #be123c; background: #fff1f2; border-radius: 8px; padding: 12px; }
  .footer { margin-top: 22px; border-top: 1px solid #cbd5e1; padding-top: 8px; font-size: 10px; color: #64748b; }
  @media print { body { margin: 0; } .no-print { display: none; } }
</style>
</head>
<body>
  <div class="no-print" style="text-align:right;margin-bottom:10px;">
    <button onclick="window.print()" style="padding:6px 14px;background:#0f172a;color:#fff;border:none;border-radius:6px;cursor:pointer;font-weight:600;">Imprimir / Guardar PDF</button>
  </div>

  <div class="header">
    <div>
      <div class="clinic">{{.Rec.ClinicaNombre}}</div>
      <div class="meta">{{if .CLUES}}CLUES: {{.CLUES}} · {{end}}Lugar y fecha: {{.Rec.LugarEmision}}, {{.FechaEmision}}</div>
      <div class="meta">Referencia normativa: {{.Rec.NormaRef}}</div>
    </div>
    <div style="text-align:right;">
      <div style="font-family:monospace;font-weight:700;">{{.Rec.Folio}}</div>
      <span class="badge {{.Rec.Estado}}">{{.EstadoLabel}}</span>
    </div>
  </div>

  <h1>{{.Rec.Titulo}}</h1>

  <div class="grid">
    <div><strong>Paciente:</strong> {{.Rec.PacienteNombre}}</div>
    <div><strong>Expediente ID:</strong> #{{.Rec.PacienteID}}</div>
    <div><strong>Fecha de nacimiento:</strong> {{.PacienteDOB}}</div>
    <div><strong>Sexo:</strong> {{.PacienteSexo}}</div>
    <div><strong>Médico que informa:</strong> {{.Rec.MedicoNombre}}</div>
    <div><strong>Cédula profesional:</strong> {{.MedicoCedula}}</div>
    {{if .RepLegal}}
    <div style="grid-column: span 2;"><strong>Familiar / Representante legal:</strong> {{.RepLegal}} {{if .RepParentesco}}({{.RepParentesco}}){{end}}</div>
    {{end}}
  </div>

  <div class="section">
    <div class="section-title">1. Acto médico autorizado (NOM-004 10.1.1.5)</div>
    <div class="box">{{.Rec.ActoAutorizado}}</div>
  </div>
  <div class="section">
    <div class="section-title">2. Beneficios esperados (NOM-004 10.1.1.6)</div>
    <div class="box">{{.Rec.BeneficiosEsperados}}</div>
  </div>
  <div class="section">
    <div class="section-title">3. Riesgos esperados y posibles complicaciones (NOM-004 10.1.1.6)</div>
    <div class="box">{{.Rec.RiesgosEsperados}}</div>
  </div>
  {{if .Alternativas}}
  <div class="section">
    <div class="section-title">4. Alternativas diagnósticas o terapéuticas</div>
    <div class="box">{{.Alternativas}}</div>
  </div>
  {{end}}
  <div class="section">
    <div class="section-title">Autorización de contingencias y urgencias (NOM-004 10.1.1.7)</div>
    <div class="box">{{.Rec.ClausulaContingencias}}</div>
  </div>
  {{if .Notas}}
  <div class="section">
    <div class="section-title">Observaciones adicionales</div>
    <div class="box">{{.Notas}}</div>
  </div>
  {{end}}

  <div class="sigs">
    <div class="sig-box">
      <div class="meta"><strong>Paciente o Representante Legal</strong> (NOM-004 10.1.1.8)</div>
      {{if .SignatureDataURL}}<img class="sig-img" src="{{.SignatureDataURL}}" alt="Firma autógrafa" />{{end}}
      <div class="sig-line"><strong>{{.SignerLabel}}</strong><br /><span class="meta">Firma autógrafa{{if .FirmadoFecha}} · {{.FirmadoFecha}}{{end}}</span></div>
    </div>
    <div class="sig-box">
      <div class="meta"><strong>Médico que proporciona la información</strong> (NOM-004 10.1.1.9)</div>
      <div class="sig-line"><strong>{{.Rec.MedicoNombre}}</strong><br /><span class="meta">Cédula: {{.MedicoCedula}}</span></div>
    </div>
    <div class="sig-box">
      <div class="meta"><strong>Testigo 1</strong> (NOM-004 10.1.1.10)</div>
      <div class="sig-line"><strong>{{.Rec.Testigo1Nombre}}</strong><br /><span class="meta">Nombre completo y firma</span></div>
    </div>
    <div class="sig-box">
      <div class="meta"><strong>Testigo 2</strong> (NOM-004 10.1.1.10)</div>
      <div class="sig-line"><strong>{{.Rec.Testigo2Nombre}}</strong><br /><span class="meta">Nombre completo y firma</span></div>
    </div>
  </div>

  {{if eq .Rec.Estado "revocado"}}
  <div class="revocation">
    <div style="font-weight:700;color:#9f1239;margin-bottom:4px;">CONSTANCIA DE REVOCACIÓN POR ESCRITO</div>
    <div><strong>Revocado por:</strong> {{.RevocadoPor}} · <strong>Fecha:</strong> {{.RevocadoFecha}}</div>
    <div style="margin-top:4px;"><strong>Motivo:</strong> {{.RevocacionMotivo}}</div>
    <div class="meta" style="margin-top:4px;">Sello de revocación SHA-256: <span style="font-family:monospace;">{{.RevocacionHash}}</span></div>
  </div>
  {{end}}

  {{if .IntegrityWarning}}
  <div class="revocation">
    <div style="font-weight:700;color:#9f1239;">{{.IntegrityWarning}}</div>
  </div>
  {{end}}

  <div class="footer">
    Documento clínico generado con Omnia Clinical (construido apegado a NOM-004-SSA3-2012 y NOM-024-SSA3-2012).
    {{if .SigHash}} · Sello de integridad SHA-256: <span style="font-family:monospace;">{{.SigHash}}</span>{{end}}
  </div>
</body>
</html>`))

func sealForPrint(warning, seal string) string {
	if warning != "" {
		return ""
	}
	return seal
}

func RenderInformedConsentHTML(rec InformedConsentRecord) (string, error) {
	deref := func(p *string, fallback string) string {
		if p == nil || strings.TrimSpace(*p) == "" {
			return fallback
		}
		return strings.TrimSpace(*p)
	}

	var sigDataURL template.URL
	integrityWarning := ""
	hasRecordedSig := (rec.SignatureImagePath != nil && strings.TrimSpace(*rec.SignatureImagePath) != "") ||
		(rec.SignatureHash != nil && strings.TrimSpace(*rec.SignatureHash) != "")
	if hasRecordedSig {
		if rec.SignatureImagePath == nil || strings.TrimSpace(*rec.SignatureImagePath) == "" {
			return "", fmt.Errorf("la carta %s registra sello de firma pero no tiene ruta de imagen de firma", rec.Folio)
		}
		b, err := os.ReadFile(strings.TrimSpace(*rec.SignatureImagePath))
		if err != nil || len(b) == 0 {
			return "", fmt.Errorf("no se pudo leer la imagen de firma almacenada para la carta %s: %w", rec.Folio, err)
		}
		// El sello se recalcula con los datos de la carta y la imagen leída; si no coincide,
		// la imagen no se imprime junto al sello original.
		stored := deref(rec.SignatureHash, "")
		if stored != "" && computeConsentSignatureHash(sealInputFromRecord(rec, deref(rec.SignedByName, "")), b) != stored {
			integrityWarning = "La firma digital almacenada no coincide con el sello de integridad de esta carta. No se imprime la firma; revisa el expediente antes de usar este documento."
		} else {
			sigDataURL = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(b))
		}
	}

	estadoLabel := rec.Estado
	switch rec.Estado {
	case "borrador":
		estadoLabel = "Borrador"
	case "firma_paciente":
		estadoLabel = "Firma paciente (pendiente médico y testigos)"
	case "firmado":
		estadoLabel = "Firmado completo"
	case "revocado":
		estadoLabel = "Revocado"
	}

	signerLabel := deref(rec.SignedByName, "")
	if signerLabel == "" {
		if rep := deref(rec.RepresentanteLegalNombre, ""); rep != "" {
			signerLabel = rep
		} else {
			signerLabel = rec.PacienteNombre
		}
	}
	firmadoFecha := ""
	if rec.FirmadoEn != nil {
		firmadoFecha = rec.FirmadoEn.Format("02/01/2006 15:04 UTC")
	}
	revFecha := ""
	if rec.RevocadoEn != nil {
		revFecha = rec.RevocadoEn.Format("02/01/2006 15:04 UTC")
	}

	data := map[string]any{
		"Rec":              rec,
		"EstadoLabel":      estadoLabel,
		"CLUES":            deref(rec.CLUES, ""),
		"FechaEmision":     rec.CreatedAt.Format("02/01/2006 15:04"),
		"PacienteDOB":      deref(rec.PacienteFechaNacimiento, "N/A"),
		"PacienteSexo":     deref(rec.PacienteSexo, "N/A"),
		"MedicoCedula":     deref(rec.MedicoCedula, "Pendiente"),
		"RepLegal":         deref(rec.RepresentanteLegalNombre, ""),
		"RepParentesco":    deref(rec.RepresentanteLegalParentesco, ""),
		"Alternativas":     deref(rec.Alternativas, ""),
		"Notas":            deref(rec.NotasAdicionales, ""),
		"SignerLabel":      signerLabel,
		"SignatureDataURL": sigDataURL,
		"FirmadoFecha":     firmadoFecha,
		"SigHash":          sealForPrint(integrityWarning, deref(rec.SignatureHash, "")),
		"IntegrityWarning": integrityWarning,
		"RevocadoPor":      deref(rec.RevocadoPorNombre, ""),
		"RevocadoFecha":    revFecha,
		"RevocacionMotivo": deref(rec.RevocacionMotivo, ""),
		"RevocacionHash":   deref(rec.RevocacionHash, ""),
	}

	var buf bytes.Buffer
	if err := informedConsentPrintTmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
