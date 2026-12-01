package tenant

import (
	"fmt"
	"net/http"
	"strconv"
)

// Заголовки, которыми внешний nginx (конкретный location/контекст
// библиотеки/филиала, например web-rabis.kz/reader-registration-alm)
// сообщает этому - общему для всех библиотек - инстансу
// reader-registration-api, к какой библиотеке/филиалу относится запрос.
// Один фронт и один бэк обслуживают все библиотеки сразу; разные
// библиотеки различаются не Host (он общий) и не URL-путём (к моменту,
// когда запрос доходит сюда, различающий префикс пути уже срезан nginx
// rewrite'ом), а именно этими заголовками, которые nginx проставляет в
// нужном location'е - и которые долетают через reader-registration (его
// собственный nginx.conf и так прокидывает клиентские заголовки на
// backend по умолчанию, отдельно ничего настраивать не нужно).
const (
	HeaderLibraryId = "X-Library-Id"
	HeaderBranchId  = "X-Branch-Id"
)

type Tenant struct {
	LibraryId int64
	BranchId  int64
}

// FromRequest читает Tenant из заголовков запроса. ok=false, если
// X-Library-Id/X-Branch-Id отсутствуют или не целые числа - значит nginx
// для этого контекста не настроен (ошибка конфигурации/роутинга, не
// клиентской заявки).
func FromRequest(r *http.Request) (Tenant, error) {
	libraryId, err := strconv.ParseInt(r.Header.Get(HeaderLibraryId), 10, 64)
	if err != nil {
		return Tenant{}, fmt.Errorf("header %s: %w", HeaderLibraryId, err)
	}

	branchId, err := strconv.ParseInt(r.Header.Get(HeaderBranchId), 10, 64)
	if err != nil {
		return Tenant{}, fmt.Errorf("header %s: %w", HeaderBranchId, err)
	}

	return Tenant{
		LibraryId: libraryId,
		BranchId:  branchId,
	}, nil
}
