package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/render"

	"github.com/web-rabis/httperrors"
	readerclient "github.com/web-rabis/reader-client"
	"github.com/web-rabis/reader-registration-api/internal/resource/http/reader/v1/dto"
	"github.com/web-rabis/reader-registration-api/internal/tenant"
	"github.com/web-rabis/reader-registration-api/internal/utils"
)

// @Summary Registration reader
// @Description Registration reader
// @Accept json
// @Produce json
// @Tags Reader
// @Param body body dto.RegistrationReaderUserRequest true "Request"
// @Success 200 {object} dto.RegistrationReaderUserResponse
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Failure 403 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 500 {object} httperrors.Response
// @Router /api/v1/reader/registration [post]
func (res *Resource) registrationReader(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// library_id/branch_id - решение пользователя, 2026-12-01: один общий
	// фронт и один общий бэк обслуживают все библиотеки/филиалы сразу,
	// разные библиотеки различаются внешним nginx-контекстом (например
	// web-rabis.kz/reader-registration-alm), а не доменом (он общий) и не
	// URL-путём (к моменту, когда запрос доходит сюда, различающий
	// префикс пути уже срезан nginx rewrite'ом). Поэтому library_id/
	// branch_id не фиксированы в конфиге процесса, а читаются на каждый
	// запрос из заголовков X-Library-Id/X-Branch-Id, которые проставляет
	// сам nginx-location конкретной библиотеки (см. internal/tenant,
	// reader-registration/nginx.conf - его собственный /api/ location и
	// так прокидывает клиентские заголовки на backend по умолчанию,
	// отдельно ничего настраивать не нужно). Отсутствие/невалидность
	// заголовков - ошибка конфигурации nginx для этого контекста, а не
	// клиентской заявки, но распознать это заранее, до самого запроса,
	// сервис не может - поэтому 400, а не 500.
	t, err := tenant.FromRequest(r)
	if err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	var request dto.RegistrationReaderUserRequest

	if err = json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}

	if err := request.Validate(); err != nil {
		_ = render.Render(w, r, httperrors.BadRequest(err))
		return
	}
	photoBytes, err := utils.ResizeImage(request.Photo, 1024, 1024, utils.ModeFit, 90)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	req, err := request.ReaderRegistrationRequest()
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	// library_id/branch_id передаются в reader не полем в теле
	// ReaderRegistrationRequest (которого там и нет), а исходящей
	// grpc-metadata - тот же готовый механизм, которым уже пользуется
	// reader-workstation-api (readerCli.WithTenant, см.
	// reader-client/tenant.go), только там значения берутся из JWT claims
	// аутентифицированного сотрудника, а тут - из t, прочитанного выше из
	// заголовков (см. комментарий над t). departmentId=0 - у публичной формы
	// регистрации нет отдела (см. doc-comment WithTenant: 0 читается reader
	// как "нет активного контекста", не ошибка).
	//
	// ВАЖНО: на стороне reader сейчас нет grpc-интерсептора, который читает
	// эту metadata (library_id/branch_id/department_id) и правда
	// проставляет branch_id на создаваемую заявку - он только
	// анонсирован комментарием в reader-client/protobuf/reader.proto, но не
	// реализован (grep по reader/internal ничего не находит). Поэтому уже
	// сегодня это не проходит бесследно мимо сервера, а просто пока
	// игнорируется им - то же самое, что уже происходит для всех вызовов
	// reader-workstation-api. Как только в reader появится этот
	// интерсептор, branch_id у заявок из этой формы начнёт проставляться
	// без каких-либо изменений здесь.
	ctx = readerclient.WithTenant(ctx, t.LibraryId, t.BranchId, 0)
	ticketNumber, status, alreadyExists, err := res.readerMan.ReaderRegistration(ctx, req, photoBytes)
	if err != nil {
		_ = render.Render(w, r, httperrors.Internal(err))
		return
	}
	render.JSON(w, r, dto.RegistrationReaderUserResponse{
		TicketNumber:  ticketNumber,
		Status:        status,
		AlreadyExists: alreadyExists,
	})
}
