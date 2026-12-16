package cmd

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/Kostaaa1/twitch/internal/cli"
	"github.com/Kostaaa1/twitch/internal/config"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
	"github.com/spf13/cobra"
)

type flags struct {
	clipsLimit  int
	videosLimit int
	criteria    string
}

var infoArgs flags

func runInfoCommand(args []string) error {
	if len(args) == 0 {
		cfg, err := config.Get()
		if err != nil {
			return err
		}
		if cfg.User.DisplayName == "" {
			return errors.New("invalid usage: info <channel_name>")
		}
		args = append(args, cfg.User.DisplayName)
	}

	c := gql.New(http.DefaultClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, channel := range args {
		about, err := c.ChannelRoot_AboutPanel(ctx, channel)
		if err != nil {
			return err
		}
		args := gql.FilterableVideoTowerArgs{
			Limit:           infoArgs.videosLimit,
			Channel:         channel,
			BroadcasterType: gql.VideoKindArchive,
			VideoSort:       gql.SortTime,
		}
		videos, err := c.FilterableVideoTowerVideos(ctx, args)
		if err != nil {
			return err
		}
		clips, err := c.ClipsCardsUser(ctx, gql.ClipsCardsUserArgs{
			Channel: channel,
			Limit:   infoArgs.clipsLimit,
			Filter:  gql.LastMonth,
		})
		if err != nil {
			return err
		}
		cli.PrintChannel(about, videos, clips)
	}

	return nil
}

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runInfoCommand(args); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
	infoCmd.PersistentFlags().IntVar(&infoArgs.videosLimit, "limit_clips", 20, "max amount of clips when displaying info")
	infoCmd.PersistentFlags().IntVar(&infoArgs.clipsLimit, "limit_videos", 20, "max amount of videos when displaying info")
	infoCmd.PersistentFlags().StringVarP(&infoArgs.criteria, "clip_filter", "f", "LAST_WEEK", "filter for clips [LAST_DAY, LAST_WEEK, LAST_MONTH, ALL]")
}
