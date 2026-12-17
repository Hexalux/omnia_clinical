package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestHospitalRoomsEquipmentAndAdmissionSchedule(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Omnia Admisión", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	nurse := models.User{TenantID: &tenant.ID, Name: "Enf. Laura Salas", Email: "laura@hospital.mx", Role: "enfermeria", Password: hashed}
	if err := model.Create(ctx, &nurse); err != nil {
		t.Fatalf("create nurse: %v", err)
	}

	// 1. Create shared room (2 beds) & individual room (enforces 1 bed max)
	shared, err := actions.CreateHospitalRoom(ctx, actions.CreateHospitalRoomInput{
		TenantID:            tenant.ID,
		Codigo:              "HAB-201",
		Nombre:              "Habitación Compartida 201",
		PisoArea:            "Piso 2",
		Tipo:                "compartida",
		CapacidadCamas:      2,
		PrecioHabitacionDia: 1200,
		PrecioCamaDia:       650,
	})
	if err != nil || shared.CapacidadCamas != 2 {
		t.Fatalf("expected shared room with 2 beds, got rec=%+v err=%v", shared, err)
	}

	indiv, err := actions.CreateHospitalRoom(ctx, actions.CreateHospitalRoomInput{
		TenantID:            tenant.ID,
		Codigo:              "SUITE-301",
		Nombre:              "Suite 301",
		PisoArea:            "Piso 3",
		Tipo:                "individual",
		CapacidadCamas:      4, // must clamp to 1 for individual rooms
		PrecioHabitacionDia: 3200,
	})
	if err != nil || indiv.CapacidadCamas != 1 {
		t.Fatalf("expected individual room clamped to 1 bed, got rec=%+v err=%v", indiv, err)
	}

	// 2. Create medical equipment with hourly & daily rates
	eq, err := actions.CreateHospitalEquipment(ctx, actions.CreateHospitalEquipmentInput{
		TenantID:   tenant.ID,
		Codigo:     "MON-10",
		Nombre:     "Monitor Multiparámetro UCI",
		Categoria:  "monitoreo",
		PrecioHora: 150,
		PrecioDia:  1800,
	})
	if err != nil || eq.PrecioDia != 1800 {
		t.Fatalf("unexpected equipment: rec=%+v err=%v", eq, err)
	}

	// 3. Schedule a hospital admission (separate from outpatient agenda)
	uid := nurse.ID
	roomID := shared.ID
	sched, err := actions.CreateAdmissionSchedule(ctx, actions.CreateAdmissionScheduleInput{
		TenantID:           tenant.ID,
		PacienteID:         88,
		CreatedByUserID:    &uid,
		RoomID:             &roomID,
		TipoIngreso:        "programado",
		FechaProgramada:    time.Now().UTC().Add(24 * time.Hour),
		DiagnosticoIngreso: "Colecistectomía programada",
		NotasEnfermeria:    "Ayuno de 8 horas, preparar bomba de infusión",
	})
	if err != nil || sched.Estado != "programada" {
		t.Fatalf("expected scheduled admission, got rec=%+v err=%v", sched, err)
	}

	// 4. Record equipment usage calculation (2 days x 1800 = 3600)
	usage, err := actions.RecordAdmissionEquipmentUsage(ctx, tenant.ID, nurse.ID, 500, 88, eq.ID, "dia", 2, "Monitoreo postoperatorio")
	if err != nil || usage.ImporteTotal != 3600 {
		t.Fatalf("expected equipment usage total 3600, got rec=%+v err=%v", usage, err)
	}

	// 5. Cancel schedule works cleanly
	if err := actions.CancelAdmissionSchedule(ctx, tenant.ID, sched.ID); err != nil {
		t.Fatalf("cancel admission schedule failed: %v", err)
	}
}
