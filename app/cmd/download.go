package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Kostaaa1/twitch/internal/cli"
	"github.com/Kostaaa1/twitch/internal/config"
	"github.com/Kostaaa1/twitch/internal/downloader"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/internal/httputil"
	"github.com/Kostaaa1/twitch/internal/logger"
	"github.com/Kostaaa1/twitch/pkg/spinner"
	"github.com/Kostaaa1/twitch/pkg/twitch/gql"
	"github.com/Kostaaa1/twitch/pkg/twitch/helix"
	"github.com/Kostaaa1/twitch/pkg/twitch/helix/auth"
	"github.com/Kostaaa1/twitch/pkg/twitch/helix/eventsub"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

var (
	threads    int
	dirPath    string
	quality    string
	watch      bool
	start, end time.Duration
	verbose    int

	channels                     []string
	limitVideos, limitClips      int
	sortVideosBy, filterVideosBy string
	filterClipsBy                string
)

func runTwitchBatchDownload(
	ctx context.Context,
	dl *downloader.Downloader,
	spin *spinner.Model,
	units []*unit.Unit,
) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, unit := range units {
		g.Go(func() error {
			err := dl.Download(ctx, unit)
			if spin != nil {
				spin.SendDone(unit.ID.String(), unit.Label(), err)
			}
			return nil
		})
	}
	g.Wait()
	return nil
}

func runTwitchEventSub(
	ctx context.Context,
	creds *auth.OAuthCreds,
	dl *downloader.Downloader,
	units []*unit.Unit,
) error {
	helix, err := helix.New(creds)
	if err != nil {
		return err
	}

	e, err := eventsub.WithWebsocket(
		ctx,
		helix,
		eventsub.WebsocketConnArgs{
			KeepaliveSeconds: 30,
			OnNotification: func(msg eventsub.EventSubMessage) {
				for _, unit := range units {
					if msg.Payload.Event.BroadcasterUserLogin == unit.Target {
						switch msg.Metadata.SubscriptionType {
						case eventsub.StreamOnline:
							// start downloading
							go dl.Download(ctx, unit)
						case eventsub.StreamOffline:
							// cancel downloading
						}
					}
				}
			},
		},
	)

	if err != nil {
		return err
	}

	// ----- Delete previous subscriptions since we are using wss its session bound ------
	// currentSubs, err := e.Subscriptions().Get().Run(ctx)
	// if err != nil {
	// 	return err
	// }
	// for _, sub := range currentSubs.Data {
	// 	if err := e.Subscriptions().Delete(sub.ID).Run(ctx); err != nil {
	// 		return err
	// 	}
	// }

	for _, unit := range units {
		user, err := helix.Users().UserLogin(unit.Target).Run(ctx)
		if err != nil {
			return err
		}

		ev := e.StreamOnlineEvent(user.Data[0].ID)

		events := []eventsub.Event{ev}
		for _, event := range events {
			resp, err := e.Subscriptions().Create(event).Run(ctx)
			if err != nil {
				return err
			}
			_ = resp
			// print(resp)
		}
	}

	subs, err := e.Subscriptions().Get().Run(ctx)
	if err != nil {
		return err
	}

	b, _ := json.MarshalIndent(subs, "", " ")
	fmt.Println(string(b))

	return e.Wait()
}

func collectChannelUnits(
	ctx context.Context,
	gqlClient *gql.Client,
	args *[]string,
) error {
	for _, channel := range channels {
		if limitVideos > 0 {
			data, err := gqlClient.FilterableVideoTowerVideos(
				ctx,
				gql.FilterableVideoTowerArgs{
					Limit:           limitVideos,
					Channel:         channel,
					BroadcasterType: gql.VideoBroadcastKind(filterVideosBy),
					VideoSort:       gql.VideoSort(sortVideosBy),
				})
			if err != nil {
				return err
			}
			for _, vod := range data.User.Videos.Edges {
				*args = append(*args, vod.Node.ID)
			}
		}

		if limitClips > 0 {
			data, err := gqlClient.ClipsCardsUser(ctx, gql.ClipsCardsUserArgs{
				Channel: channel,
				Limit:   limitClips,
				Filter:  gql.CriteriaFilter(filterClipsBy),
			})
			if err != nil {
				return err
			}
			for _, clip := range data.User.Clips.Edges {
				*args = append(*args, clip.Node.Slug)
			}
		}
	}

	return nil
}

func runProcess(
	cfg *config.Config,
	httpClient *http.Client,
	args []string,
) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gqlClient := gql.New(httpClient)

	parseUnit := cli.ParseUnit{
		Inputs:  args,
		Quality: quality,
		Start:   start,
		End:     end,
		DirPath: dirPath,
	}

	if len(channels) > 0 {
		if err := collectChannelUnits(ctx, gqlClient, &parseUnit.Inputs); err != nil {
			return err
		}
	}

	twitchUnits, kickUnits, spinnerUnits, err := cli.ParseUnits(parseUnit)
	if err != nil {
		return err
	}
	_ = kickUnits

	l := slog.New(slog.DiscardHandler)
	if verbose > 0 {
		l = logger.New(os.Stderr, verbose)
		cfg.Downloader.Spinner.Enabled = false
	}

	twitchDl := downloader.New(gqlClient, httpClient)
	mainGroup, ctx := errgroup.WithContext(ctx)

	var spin *spinner.Model
	if verbose > 0 {
		for _, u := range spinnerUnits {
			if u.Err != nil {
				l.Error("invalid input", "input", u.ID, "error", u.Err)
			}
		}
	} else if cfg.Downloader.Spinner.Enabled && len(spinnerUnits) > 0 {
		spin = spinner.New(spinnerUnits)
	}

	if spin != nil {
		twitchDl.SetProgressNotifier(func(p downloader.Progress) {
			spin.SendProgress(p.ID, p.Label, p.Bytes)
		})
		mainGroup.Go(func() error {
			defer cancel()
			return spin.Run(ctx)
		})
	}

	if len(twitchUnits) > 0 {
		mainGroup.Go(func() error {
			downloadGroup, ctx := errgroup.WithContext(ctx)
			downloadGroup.Go(func() error {
				if watch {
					return runTwitchEventSub(ctx, &cfg.OAuthCreds, twitchDl, twitchUnits)
				}
				return runTwitchBatchDownload(ctx, twitchDl, spin, twitchUnits)
			})
			downloadGroup.Wait()
			return nil
		})
	}

	return mainGroup.Wait()
}

func runDownloadCmd(args []string) error {
	cfg, err := config.Get()
	if err != nil {
		return err
	}
	defer func() {
		// TODO: avoid saving when not changed
		// if err := config.Save(cfg); err != nil {
		// 	log.Fatal(err)
		// }
	}()

	if dirPath == "" {
		dirPath = cfg.Downloader.Path
	}

	httpClient := &http.Client{
		Transport: httputil.NewBrowserTransport(
			http.DefaultTransport,
			httputil.WithBrowserMimic(),
			// httputil.WithLog(log),
		),
	}

	return runProcess(cfg, httpClient, args)
}

var cmd = &cobra.Command{
	Use:   "download",
	Short: "download twitch media [livestreams, videos, clips]",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDownloadCmd(args); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	flagset := cmd.PersistentFlags()
	flagset.CountVarP(&verbose, "v", "v", "print logs to stderr instead of showing the spinner")
	flagset.IntVarP(&threads, "threads", "t", 0, "")
	flagset.StringVarP(&dirPath, "path", "p", "", "download destination")
	flagset.StringVarP(&quality, "quality", "q", "", "quality for units")
	flagset.DurationVarP(&start, "start", "s", 0, "start timestamp for VOD units")
	flagset.DurationVarP(&end, "end", "e", 0, "end timestamp for VOD units")
	flagset.BoolVarP(&watch, "watch", "w", false, "watch Twitch channels and automatically start recording when livestreams go online; can be used as a background process")
	// flagset.StringVar(&resumeDownload, "", "w", false, "")
	// flagset.StringVar(&resume_download, "resume", false, "first check selected output dir,")
	// new flags: per channel download
	// ./twitch download --channels=channelname_1.channelnme_2 --limit-clips=20 --filter-clips-by=all --limit-videos
	flagset.StringSliceVar(&channels, "channels", []string{}, "channels")
	flagset.IntVar(&limitClips, "limit-clips", 0, "limit number of clips for specified channel: default 0, max 100")
	flagset.IntVar(&limitVideos, "limit-videos", 0, "limit number of videos for specified channel: default 0, max 100")
	flagset.StringVar(&filterClipsBy, "filter-clips-by", "", "filter clips by: last_day, last_week, last_month, all_time. default is 'last_day'")
	flagset.StringVar(&sortVideosBy, "sort-videos-by", "", "sort videos by: time, views. default is 'time'")
	flagset.StringVar(&filterVideosBy, "filter-videos-by", "", "filter videos by: archive (past broadcasts), highlight, upload. default is 'archive'")
	rootCmd.AddCommand(cmd)
}
