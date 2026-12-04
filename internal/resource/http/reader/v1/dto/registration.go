package dto

import (
	"errors"
	"strings"
	"time"

	rcmodel "github.com/web-rabis/reader-client/model"
	"github.com/web-rabis/reader-registration-api/internal/utils"
)

type RegistrationReaderUserRequest struct {
	Iin            string `json:"iin,omitempty"`
	Lastname       string `json:"lastname,omitempty"`
	Middlename     string `json:"middlename,omitempty"`
	Firstname      string `json:"firstname,omitempty"`
	BirthDate      string `json:"birthDate,omitempty"`
	Address        string `json:"address,omitempty"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	Sex            *int64 `json:"sex,omitempty"`
	Nationality    *int64 `json:"nationality,omitempty"`
	Education      *int64 `json:"education,omitempty"`
	SocialStatus   *int64 `json:"socialStatus,omitempty"`
	Speciality     *int64 `json:"speciality,omitempty"`
	Institution    *int64 `json:"institution,omitempty"`
	Faculty        *int64 `json:"faculty,omitempty"`
	Course         string `json:"course,omitempty"`
	WorkPlace      string `json:"workPlace,omitempty"`
	Position       string `json:"position,omitempty"`
	WorkPhone      string `json:"workPhone,omitempty"`
	AcademicDegree *int64 `json:"academicDegree,omitempty"`
	Photo          string `json:"photo,omitempty"`
}

type RegistrationReaderUserResponse struct {
	TicketNumber int64  `json:"ticketNumber"`
	Status       string `json:"status"` // "pending" | "active" | "rejected"
	// AlreadyExists - true, если ticketNumber/status относятся к уже
	// существовавшей записи (активный читатель или ранее поданная
	// pending-заявка с тем же Iin), а не к только что созданной этим
	// вызовом заявке - см. комментарий у reader-client/protobuf/reader.proto
	// ReaderRegistrationResponse.
	AlreadyExists bool `json:"alreadyExists"`
}

func (r *RegistrationReaderUserRequest) Validate() error {
	if r.Photo == "" {
		return errors.New("загрузите фото")
	}
	if r.Iin == "" {
		return errors.New("введите ИИН")
	}
	if r.BirthDate == "" {
		return errors.New("введите дату рождения")
	}
	if r.Lastname == "" {
		return errors.New("введите фамилию")
	}
	if r.Firstname == "" {
		return errors.New("введите имя")
	}
	if r.Sex == nil || *r.Sex == 0 {
		return errors.New("укажите пол")
	}
	if r.Nationality == nil || *r.Nationality == 0 {
		return errors.New("укажите национальность")
	}
	if r.Phone == "" {
		return errors.New("введите номер телефона")
	}
	if r.Email == "" {
		return errors.New("введите email")
	}
	if r.Address == "" {
		return errors.New("введите адрес")
	}
	if len(strings.Trim(r.Iin, " ")) != 12 {
		return errors.New("иин неверный")
	}
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return errors.New("неверный формат даты рождения")
	}
	beginIin := birthDate.Format("060102")
	if len(strings.Trim(r.Iin, " ")) != 12 {
		return errors.New("иин неверный")
	}
	if beginIin != r.Iin[:6] {
		return errors.New("иин неверный.")
	}
	if !utils.ValidateIIN(r.Iin) {
		return errors.New("иин неверный..")
	}
	return nil
}

// PhotoKey тут не проставляем - фото загружается в MinIO/S3 и ссылка
// проставляется в manager/reader.Manager.ReaderRegistration (байты туда
// передаются отдельным параметром, в обход этого DTO).
//
// TypeCard не передаём: раньше тут был один статический READER_TYPE_CARD
// на весь сервис - неверно для общего на все библиотеки reader-sервиса.
// Правильный, per-библиотечный дефолт типа билета резолвится позже,
// при одобрении заявки (см. ReaderApprove в reader).
func (r *RegistrationReaderUserRequest) ReaderRegistrationRequest() (*rcmodel.ReaderRegistrationRequest, error) {
	birthDate, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return nil, err
	}
	return &rcmodel.ReaderRegistrationRequest{
		Iin:            r.Iin,
		Firstname:      r.Firstname,
		Middlename:     r.Middlename,
		Lastname:       r.Lastname,
		BirthDate:      &birthDate,
		Address:        r.Address,
		Email:          r.Email,
		Phone:          r.Phone,
		WorkPhone:      r.WorkPhone,
		WorkPlace:      r.WorkPlace,
		Position:       r.Position,
		Course:         r.Course,
		Faculty:        dictId(r.Faculty),
		AcademicDegree: dictId(r.AcademicDegree),
		Institution:    dictId(r.Institution),
		Education:      dictId(r.Education),
		Speciality:     dictId(r.Speciality),
		Nationality:    dictId(r.Nationality),
		SocialStatus:   dictId(r.SocialStatus),
		Sex:            dictId(r.Sex),
	}, nil
}
func dictId(id *int64) *int64 {
	if id == nil {
		return nil
	}
	return id
}
