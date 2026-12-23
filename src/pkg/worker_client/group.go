package worker_client

import (
	"errors"
	"fmt"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
	"github.com/ctfloyd/hazelmere-worker/src/pkg/worker_api"
)

var ErrGroupNotFound = errors.Join(ErrHazelmereWorkerClient, errors.New("group not found"))

type Group struct {
	prefix string
	client *hz_client.HttpClient
}

func newGroup(client *hz_client.HttpClient) *Group {
	mappings := map[string]error{
		worker_api.ErrorCodeGroupNotFound: ErrGroupNotFound,
	}
	client.AddErrorMappings(mappings)

	return &Group{
		prefix: "group",
		client: client,
	}
}

func (g *Group) GenerateSnapshotOnDemand(groupId string) (worker_api.GenerateOnDemandGroupSnapshotResponse, error) {
	url := fmt.Sprintf("%s/snapshot/on-demand/%s", g.getBaseUrl(), groupId)
	var response worker_api.GenerateOnDemandGroupSnapshotResponse
	err := g.client.Get(url, &response)
	if err != nil {
		return worker_api.GenerateOnDemandGroupSnapshotResponse{}, err
	}
	return response, nil
}

func (g *Group) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", g.client.GetV1Url(), g.prefix)
}
