package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/legacy"
	"app/models"
)

func sameTenant(user *models.User, tenantID int64) bool {
	return user != nil && user.TenantID != nil && *user.TenantID == tenantID
}

// UpdateClinicalNote mirrors PHP ClinicalNotePolicy::update:
// only the original author in the same tenant may edit a draft note.
func UpdateClinicalNote(note legacy.ClinicalNoteRecord) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !sameTenant(user, note.TenantID) {
			return auth.Deny("No tienes acceso a notas de otra clínica.")
		}
		if note.AutorID != user.ID {
			return auth.Deny("Solo el autor de la nota clínica puede editarla.")
		}
		if note.FirmadaEn != nil || note.Estado == "firmada" || note.Estado == "firmado" {
			return auth.Deny("Una nota clínica firmada es inmutable.")
		}
		return auth.Allow(true)
	}
}

// SignClinicalNote mirrors PHP ClinicalNotePolicy::sign:
// signing is a personal act of the author; not even an admin may sign another doctor's note.
func SignClinicalNote(note legacy.ClinicalNoteRecord) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !sameTenant(user, note.TenantID) {
			return auth.Deny("No tienes acceso a notas de otra clínica.")
		}
		if note.AutorID != user.ID {
			return auth.Deny("Solo el autor puede firmar su propia nota clínica.")
		}
		if note.FirmadaEn != nil || note.Estado == "firmada" || note.Estado == "firmado" {
			return auth.Deny("La nota clínica ya fue firmada.")
		}
		return auth.Allow(true)
	}
}

// AmendClinicalNote mirrors PHP ClinicalNotePolicy::amend:
// only the author may add an amendment to a signed note.
func AmendClinicalNote(note legacy.ClinicalNoteRecord) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !sameTenant(user, note.TenantID) {
			return auth.Deny("No tienes acceso a notas de otra clínica.")
		}
		if note.AutorID != user.ID {
			return auth.Deny("Solo el autor puede registrar una enmienda sobre su nota.")
		}
		if note.FirmadaEn == nil && note.Estado != "firmada" && note.Estado != "firmado" {
			return auth.Deny("Solo se pueden enmendar notas clínicas firmadas.")
		}
		return auth.Allow(true)
	}
}
