package gql

import (
	"context"
	"fmt"
)

func (gql *Client) ShelfContentEdge() {
}

// func (tw *Client) IsChannelLive(ctx context.Context, channelName string) (bool, error) {
// 	data, err := tw.StreamMetadata(ctx, channelName)
// 	if err != nil {
// 		return false, fmt.Errorf("failed to get the stream metadata for user: %s. error: %v", channelName, err)
// 	}
// 	return len(data.User.Stream.ID) > 0, nil
// }

func (tw *Client) UseLiveBroadcast(ctx context.Context, channelName string) (*UseLiveBroadcast, error) {
	payload := persistedPayload("UseLiveBroadcast", map[string]any{
		"channelLogin": channelName,
	})

	var broadcast UseLiveBroadcast
	if err := sendGqlLoadAndDecode(ctx, tw.http, &broadcast, payload); err != nil {
		return nil, err
	}

	return &broadcast, nil
}

func (tw *Client) StreamMetadata(ctx context.Context, channel string) (*NielsenContentMetadata, error) {
	payload := persistedPayload("NielsenContentMetadata", map[string]any{
		"isCollectionContent": false,
		"isLiveContent":       true,
		"isVODContent":        false,
		"collectionID":        "",
		"login":               channel,
		"vodID":               "",
	})

	var stream NielsenContentMetadata
	if err := sendGqlLoadAndDecode(ctx, tw.http, &stream, payload); err != nil {
		return nil, err
	}

	return &stream, nil
}

func (tw *Client) StreamPlaybackAccessToken(ctx context.Context, channel string) (*PlaybackAccessToken, error) {
	payload := Payload{
		OperationName: "PlaybackAccessToken_Template",
		Query:         playbackAccessTokenQuery,
		Variables: map[string]any{
			"isLive":     true,
			"login":      channel,
			"isVod":      false,
			"vodID":      "",
			"playerType": "site",
		},
	}

	var data StreamPlaybackAccessToken_Template
	if err := sendGqlLoadAndDecode(ctx, tw.http, &data, payload); err != nil {
		return nil, err
	}

	at := data.PlaybackAccessToken

	if at.Value == "" || at.Signature == "" {
		return nil, fmt.Errorf("[STREAM expired] sorry. Unless you've got a time machine, that content is unavailable")
	}

	return &at, nil
}
