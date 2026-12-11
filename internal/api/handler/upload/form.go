package upload

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/humanize"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"strings"
)

func NewDossierForm(
	dossierFieldName string,
	maxDossierSize int64,
	errs *response.FormErrorsResponse,
	logger *slog.Logger,
) *DossierForm {
	return &DossierForm{
		dossierFieldName: dossierFieldName,
		maxDossierSize:   maxDossierSize,
		errs:             errs,
		logger:           logger,
	}
}

type DossierForm struct {
	errs             *response.FormErrorsResponse
	dossierFieldName string
	maxDossierSize   int64
	logger           *slog.Logger
}

type DossierFormDTO struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	ThreatLevel     int      `json:"threat_level"`
	Vulnerabilities []string `json:"vulnerabilities"`
}

var ErrInvalidDossier = errors.New("Invalid dossier")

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

	f.parseJSON(dossieers[0], &result)

	if f.errs.HasErrors() {
		return DossierFormDTO{}
	}

	return result
}

func (f *DossierForm) parseJSON(dossier string, result *DossierFormDTO) {
	reader := strings.NewReader(dossier)
	dec := jsontext.NewDecoder(reader, jsontext.AllowDuplicateNames(true))

	if err := dec.SkipValue(); err != nil {
		f.logger.Debug("JSON validate error", slog.String("error", err.Error()))
		f.errs.SetError(f.dossierFieldName, "Значение должно быть валидным JSON")
		return
	}

	_, err := dec.ReadToken()
	if !errors.Is(err, io.EOF) {
		f.logger.Debug("JSON validate error", slog.String("error", err.Error()))
		f.errs.SetError(f.dossierFieldName, "Значение должно быть валидным JSON")
		return
	}

	reader.Seek(0, io.SeekStart)

	tok, err := dec.ReadToken()

	if err != nil {
		f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
		f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
		return
	}

	hasName := false
	hasDescription := false
	hasThreatLevel := false
	hasVulnerabilities := false

	if tok.Kind() != '{' {
		f.logger.Debug("JSON unexpected token", slog.String("expected", "{"), slog.String("actual", tok.Kind().String()))
		f.errs.SetError(f.dossierFieldName, "Значение должно быть JSON-объектом")
		return
	}

	for dec.PeekKind() != '}' {
		if dec.PeekKind() == jsontext.KindInvalid {
			f.logger.Debug("JSON parsing error", slog.String("error", dec.PeekKind().String()))
			f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
			return
		}

		keyTok, err := dec.ReadToken()
		if err != nil {
			f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
			f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
			return
		}
		key := keyTok.String()

		switch key {
		case "name":
			isString := true
			if k := dec.PeekKind(); k != jsontext.KindString {
				isString = false
			}
			valTok, err := dec.ReadToken()
			if err != nil {
				f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
				f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
				return
			}
			if hasName {
				f.errs.AddError(f.dossierFieldName, "Дубликат поля \"name\"")
				break
			}
			hasName = true
			if !isString {
				f.errs.AddError(f.dossierFieldName, "Поле \"name\" должно быть строкой")
				break
			}
			name := strings.TrimSpace(valTok.String())
			result.Name = name
			if result.Name == "" {
				f.errs.AddError(f.dossierFieldName, "Значение \"name\" не может быть пустым")
			}

		case "description":
			isString := true
			if k := dec.PeekKind(); k != jsontext.KindString {
				isString = false
			}
			valTok, err := dec.ReadToken()
			if err != nil {
				f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
				f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
				return
			}
			if hasDescription {
				f.errs.AddError(f.dossierFieldName, "Дубликат поля \"description\"")
				break
			}
			hasDescription = true
			if !isString {
				f.errs.AddError(f.dossierFieldName, "Поле \"description\" должно быть строкой")
				break
			}
			description := strings.TrimSpace(valTok.String())
			result.Description = description

			if result.Description == "" {
				f.errs.AddError(f.dossierFieldName, "Значение \"description\" не может быть пустым")
			}

		case "threat_level":
			isNumber := true
			if k := dec.PeekKind(); k != jsontext.KindNumber {
				isNumber = false
			}
			valTok, err := dec.ReadToken()
			if err != nil {
				f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
				f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
				return
			}
			if hasThreatLevel {
				f.errs.AddError(f.dossierFieldName, "Дубликат поля \"threat_level\"")
				break
			}
			hasThreatLevel = true
			if !isNumber {
				f.errs.AddError(f.dossierFieldName, "Поле \"threat_level\" должно быть целым числом")
				break
			}
			threatLevel, err := valTok.Int()
			if err != nil {
				f.errs.AddError(f.dossierFieldName, "Поле \"threat_level\" должно быть целым числом")
				break
			}
			result.ThreatLevel = int(threatLevel)

			if result.ThreatLevel < 1 || result.ThreatLevel > 10 {
				f.errs.AddError(f.dossierFieldName, "Поле \"threat_level\" должно быть от 1 до 10 включительно")
			}

		case "vulnerabilities":
			vulnerabilities, fails, err := f.parseStringSlice(dec)
			if err != nil {
				f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
				f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
				return
			}
			if hasVulnerabilities {
				f.errs.AddError(f.dossierFieldName, "Дубликат поля \"vulnerabilities\"")
				break
			}
			hasVulnerabilities = true
			result.Vulnerabilities = vulnerabilities
			if len(fails) != 0 {
				for _, fail := range fails {
					f.errs.AddError(f.dossierFieldName, fail)
				}
				break
			}
			if len(result.Vulnerabilities) == 0 {
				f.errs.AddError(f.dossierFieldName, "Значение \"vulnerabilities\" не может быть пустым")
			}

		default:
			f.errs.AddError(f.dossierFieldName, fmt.Sprintf("Неизвестное поле \"%s\"", key))
			if err := dec.SkipValue(); err != nil {
				f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
				f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
				return
			}
		}
	}

	if _, err := dec.ReadToken(); err != nil {
		f.logger.Debug("JSON parsing error", slog.String("error", err.Error()))
		f.errs.SetError(f.dossierFieldName, "Ошибка парсинга JSON-объекта")
		return
	}

	if !hasName {
		f.errs.AddError(f.dossierFieldName, "Поле \"name\" обязательно")
	}
	if !hasDescription {
		f.errs.AddError(f.dossierFieldName, "Поле \"description\" обязательно")
	}
	if !hasThreatLevel {
		f.errs.AddError(f.dossierFieldName, "Поле \"threat_level\" обязательно")
	}
	if !hasVulnerabilities {
		f.errs.AddError(f.dossierFieldName, "Поле \"vulnerabilities\" обязательно")
	}
}

func (f *DossierForm) parseStringSlice(dec *jsontext.Decoder) ([]string, []string, error) {
	items := make([]string, 0)
	fails := make([]string, 0)

	isArray := true
	if k := dec.PeekKind(); k != '[' {
		f.logger.Debug("JSON unexpected token", slog.String("expected", "["), slog.String("actual", k.String()))
		isArray = false
	}

	if _, err := dec.ReadToken(); err != nil {
		return items, fails, err
	}

	if !isArray {
		fails = append(fails, "Поле \"vulnerabilities\" должно быть массивом")
		return items, fails, nil
	}

	idx := 0
	for dec.PeekKind() != ']' {
		k := dec.PeekKind()
		if k == jsontext.KindInvalid {
			_, err := dec.ReadToken()
			return items, fails, err
		}

		idx++
		if k != jsontext.KindString {
			if err := dec.SkipValue(); err != nil {
				return items, fails, err
			}

			fails = append(fails, fmt.Sprintf("Поле \"vulnerabilities[%d]\" должно быть строкой", idx-1))
			continue
		}

		elemTok, err := dec.ReadToken()
		if err != nil {
			return items, fails, err
		}

		items = append(items, elemTok.String())
	}

	if _, err := dec.ReadToken(); err != nil {
		return items, fails, err
	}

	return items, fails, nil
}
