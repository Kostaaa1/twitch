package gql

import (
	"context"
	"fmt"
)

type MediaKind string

const (
	KindVideo  MediaKind = "video"
	KindClip   MediaKind = "clip"
	KindStream MediaKind = "stream"
)

const mediaInfoQuery = `query MediaInfo_Template($vodID: ID, $slug: ID!, $login: String!, $isVod: Boolean!, $isClip: Boolean!, $isLive: Boolean!) {
	video(id: $vodID) @include(if: $isVod) {
		title
		createdAt
		owner { login }
	}
	clip(slug: $slug) @include(if: $isClip) {
		title
		createdAt
		broadcaster { login }
		curator { login }
	}
	user(login: $login) @include(if: $isLive) {
		login
		broadcastSettings { title }
		stream { id createdAt }
	}
}`

type MediaInfoInput struct {
	VodID       string
	ChannelName string
	ClipSlug    string
	Kind        MediaKind
}

func (tw *Client) MediaInfo(ctx context.Context, input MediaInfoInput) (*MediaInfo, error) {
	kind := input.Kind

	if kind != KindVideo && kind != KindClip && kind != KindStream {
		return nil, fmt.Errorf("media info: unknown kind %q", kind)
	}

	payload := Payload{
		OperationName: "MediaInfo_Template",
		Query:         mediaInfoQuery,
		Variables: map[string]any{
			"isVod":  kind == KindVideo,
			"vodID":  input.VodID,
			"isClip": kind == KindClip,
			"slug":   input.ClipSlug,
			"isLive": kind == KindStream,
			"login":  input.ChannelName,
		},
	}

	var data MediaInfo_Template
	if err := sendGqlLoadAndDecode(ctx, tw.http, &data, payload); err != nil {
		return nil, err
	}

	var info MediaInfo

	switch {
	case data.Video != nil:
		info.Title = data.Video.Title
		info.CreatedAt = data.Video.CreatedAt
		if data.Video.Owner != nil {
			info.Channel = data.Video.Owner.Login
		}

	case data.Clip != nil:
		info.Title = data.Clip.Title
		info.CreatedAt = data.Clip.CreatedAt
		if data.Clip.Broadcaster != nil {
			info.Channel = data.Clip.Broadcaster.Login
		}
		if data.Clip.Curator != nil {
			info.Clipper = data.Clip.Curator.Login
		}

	case data.User != nil:
		if data.User.Stream == nil {
			return nil, fmt.Errorf("channel name %s is not live or does not exist", input.ChannelName)
		}
		info.Channel = data.User.Login
		info.CreatedAt = data.User.Stream.CreatedAt
		info.StreamID = data.User.Stream.ID
		if data.User.BroadcastSettings != nil {
			info.Title = data.User.BroadcastSettings.Title
		}

	}

	return &info, nil
}
