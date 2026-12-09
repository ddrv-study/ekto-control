package upload

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/humanize"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"strings"
)

func NewDossierForm(
	dossierFieldName string,
	maxDossierSize int64,
	errs *response.FormErrorsResponse,
) *DossierForm {
	return &DossierForm{
		dossierFieldName: dossierFieldName,
		maxDossierSize:   maxDossierSize,
		errs:             errs,
	}
}

type DossierForm struct {
	errs             *response.FormErrorsResponse
	dossierFieldName string
	maxDossierSize   int64
}

type DossierFormDTO struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	ThreatLevel     int      `json:"threat_level"`
	Vulnerabilities []string `json:"vulnerabilities"`
}

func (f *DossierForm) Parse(form *multipart.Form) DossierFormDTO {
	dossieers := form.Value[f.dossierFieldName]
	if len(dossieers) == 0 {
		f.errs.AddError(f.dossierFieldName, "Поле обязательно для заполнения")
		return DossierFormDTO{}
	}
	if len(dossieers) > 1 {
		f.errs.AddError(f.dossierFieldName, "Поле не может содержать несколько значений")
		return DossierFormDTO{}
	}

	var result DossierFormDTO
	data := dossieers[0]
	if len(data) > int(f.maxDossierSize) {
		f.errs.AddError(f.dossierFieldName, fmt.Sprintf("Размер досье не должен превышать %s", humanize.Bytes(uint64(f.maxDossierSize))))
		return DossierFormDTO{}
	}

	decoder := json.NewDecoder(strings.NewReader(dossieers[0]))

	if err := decoder.Decode(&result); err != nil {
		f.errs.AddError(f.dossierFieldName, "Значение должно быть валидным JSON")
		return DossierFormDTO{}
	}

	if result.Name == "" {
		f.errs.AddError(f.dossierFieldName, "Значение \"name\" не должно быть пустым")
	}

	if result.Description == "" {
		f.errs.AddError(f.dossierFieldName, "Значение \"description\" не должно быть пустым")
	}

	if result.ThreatLevel <= 0 || result.ThreatLevel > 10 {
		f.errs.AddError(f.dossierFieldName, "Значение \"threat_level\" должно быть от 1 до 10")
	}

	if len(result.Vulnerabilities) == 0 {
		f.errs.AddError(f.dossierFieldName, "Значение \"vulnerabilities\" не должно быть пустым")
	}

	for key, item := range result.Vulnerabilities {
		if item == "" {
			f.errs.AddError(f.dossierFieldName, fmt.Sprintf("Значение \"vulnerabilities.%d\" не должно быть пустым", key))
		}
	}

	return result
}
