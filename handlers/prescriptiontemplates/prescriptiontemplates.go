package prescriptiontemplates

import (
	"encoding/json"
	"io"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

type SaveTemplatePayload struct {
	ID          int64                      `json:"id"`
	Name        string                     `json:"name"`
	PaperSize   string                     `json:"paper_size"`
	PresetKey   string                     `json:"preset_key"`
	LogoURL     string                     `json:"logo_url"`
	AccentColor string                     `json:"accent_color"`
	Layout      actions.PrescriptionLayout `json:"layout"`
	IsDefault   bool                       `json:"is_default"`
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	saved, _ := actions.ListPrescriptionTemplates(r, tenant.ID)
	presets := actions.PresetPrescriptionTemplates()
	vars := actions.PrescriptionVariables()

	return inertia.Render("Clinical/PrescriptionDesigner", inertia.Props{
		"templates": saved,
		"presets":   presets,
		"variables": vars,
		"mandatory": actions.MandatoryPrescriptionKeys(),
	})
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var body SaveTemplatePayload
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	rec, err := actions.SavePrescriptionTemplate(r, tenant.ID, user.ID, actions.SavePrescriptionTemplateInput{
		ID:          body.ID,
		Name:        body.Name,
		PaperSize:   body.PaperSize,
		PresetKey:   body.PresetKey,
		LogoURL:     body.LogoURL,
		AccentColor: body.AccentColor,
		Layout:      body.Layout,
		IsDefault:   body.IsDefault,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rec)
}

func Destroy(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.DeletePrescriptionTemplate(r, tenant.ID, id); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("prescription_templates.index").With("status", "Plantilla de receta eliminada.")
}

func UploadLogo(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	file, header, err := r.FormFile("logo")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 2*1024*1024+1))
	if err != nil {
		return web.Fail(err)
	}
	url, err := actions.SavePrescriptionLogo(tenant.ID, header.Filename, data)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()})
	}
	return web.JSON(map[string]any{"logo_url": url})
}

func ShowLogo(r *web.Request) *web.Response {
	filename := r.PathValue("filename")
	fullPath, mime, err := actions.ResolvePrescriptionLogoPath(filename)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	resp := web.File(fullPath)
	resp.Header.Set("Content-Type", mime)
	resp.Header.Set("X-Content-Type-Options", "nosniff")
	resp.Header.Set("Cache-Control", "public, max-age=604800")
	return resp
}
