package gql

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Kostaaa1/twitch/internal/httputil"
)

const (
	gqlURL   = "https://gql.twitch.tv/gql"
	clientID = "kimne78kx3ncx6brgo4mv6wki5h1ko"
)

var queryHashes = map[string]string{
	"ChannelRoot_AboutPanel":        "3b9cd4edd28e8e6f7ba6152a56157bc2b1c1a8f6e81d70808ad1b85250e5288f",
	"ClipsCards__User":              "1cd671bfa12cec480499c087319f26d21925e9695d1f80225aae6a4354f23088",
	"FilterableVideoTower_Videos":   "67004f7881e65c297936f32c75246470629557a393788fb5a69d6d9a25a8fd5f",
	"NielsenContentMetadata":        "2dbf505ee929438369e68e72319d1106bb3c142e295332fac157c90638968586",
	"ShareClipRenderStatus":         "caf6ca9230dbca3314a0bca6f290c44bb26dfd6014c132c8f4c359750f4a87a5",
	"UseLiveBroadcast":              "0b47cc6d8c182acd2e78b81c8ba5414a5a38057f2089b1bbcfa6046aae248bd2",
	"VideoCommentsByOffsetOrCursor": "b70a3591ff0f4e0313d126c6a1502d79a1c02baebb288227c582044aa76adf6a",
	"VideoMetadata":                 "45111672eea2e507f8ba44d101a61862f9c56b11dee09a15634cb75cb9b9084d",
}

type Client struct {
	http *http.Client
}

type GQLError struct {
	Message string `json:"message,omitempty"`
}

type GQLResponse[T any] struct {
	Data       T          `json:"data"`
	Errors     []GQLError `json:"errors,omitempty"`
	Extensions struct {
		DurationMilliseconds int    `json:"durationMilliseconds"`
		OperationName        string `json:"operationName"`
		RequestID            string `json:"requestID"`
	} `json:"extensions"`
}

func New(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{http: httpClient}
}

type PersistedQuery struct {
	Version    int    `json:"version"`
	Sha256Hash string `json:"sha256Hash"`
}

type Extensions struct {
	PersistedQuery PersistedQuery `json:"persistedQuery"`
}

type Payload struct {
	OperationName string         `json:"operationName,omitempty"`
	Query         string         `json:"query,omitempty"`
	Variables     map[string]any `json:"variables,omitempty"`
	Extensions    *Extensions    `json:"extensions,omitempty"`
}

func persistedPayload(operation string, variables map[string]any) Payload {
	return Payload{
		OperationName: operation,
		Variables:     variables,
		Extensions: &Extensions{
			PersistedQuery: PersistedQuery{
				Version:    1,
				Sha256Hash: queryHashes[operation],
			},
		},
	}
}

func sendGqlLoadAndDecode[T any](
	ctx context.Context,
	httpClient *http.Client,
	dst *T,
	payload Payload,
) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	reader := bytes.NewReader(b)

	h := http.Header{}
	h.Set("Client-Id", clientID)
	h.Set("Content-Type", "application/json")

	var resp GQLResponse[T]
	if err := httputil.DoJSON(
		ctx,
		httpClient,
		gqlURL,
		http.MethodPost,
		reader,
		&resp,
		h,
	); err != nil {
		return err
	}

	if len(resp.Errors) > 0 {
		var err error
		for _, gqlerr := range resp.Errors {
			err = errors.Join(err, errors.New(gqlerr.Message))
		}
		return err
	}
	*dst = resp.Data

	return nil
}
