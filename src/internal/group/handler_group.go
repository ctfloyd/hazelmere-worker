package group

import (
	"errors"
	"fmt"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"github.com/ctfloyd/hazelmere-worker/src/internal/common/handler"
	"github.com/ctfloyd/hazelmere-worker/src/internal/service_error"
	"github.com/ctfloyd/hazelmere-worker/src/pkg/worker_api"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type GroupHandler struct {
	logger  hz_logger.Logger
	service GroupSnapshotService
}

func NewGroupHandler(logger hz_logger.Logger, service GroupSnapshotService) *GroupHandler {
	return &GroupHandler{logger, service}
}

func (gh *GroupHandler) RegisterRoutes(mux *chi.Mux, version handler.ApiVersion) {
	if version == handler.ApiVersionV1 {
		mux.Get(fmt.Sprintf("/v1/group/snapshot/on-demand/{groupId:%s}", hz_handler.RegexUuid), gh.CreateSnapshot)
	}
}

func (gh *GroupHandler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	groupId := chi.URLParam(r, "groupId")

	snapshot, err := gh.service.MakeSnapshotForGroup(r.Context(), groupId)
	if err != nil {
		if errors.Is(err, ErrGroupNotFound) {
			gh.logger.WarnArgs(r.Context(), "Group %s was not found while creating an on demand snapshot.", groupId)
			hz_handler.Error(w, service_error.GroupNotFound, "Group does not exist.")
			return
		}

		gh.logger.ErrorArgs(r.Context(), "Could not create on demand group snapshot: %v", err)
		hz_handler.Error(w, service_error.Internal, "Could not create on demand group snapshot.")
		return
	}

	hz_handler.Ok(w, worker_api.GenerateOnDemandGroupSnapshotResponse{SnapshotId: snapshot.Id})
}
