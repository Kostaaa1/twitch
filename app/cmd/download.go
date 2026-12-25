package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

type downloaderFlags struct {
	threads    int
	path       string
	output     string
	quality    string
	watch      bool
	logFile    bool
	start, end time.Duration
	verbose    int

	channels                     []string
	limitVideos, limitClips      int
	sortVideosBy, filterVideosBy string
	filterClipsBy                string
}

var flag downloaderFlags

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
					if msg.Payload.Event.BroadcasterUserLogin == unit.Target.ChannelName {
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
		user, err := helix.Users().UserLogin(unit.Target.ChannelName).Run(ctx)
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
	for _, channel := range flag.channels {
		if flag.limitVideos > 0 {
			data, err := gqlClient.FilterableVideoTowerVideos(
				ctx,
				gql.FilterableVideoTowerArgs{
					Limit:           flag.limitVideos,
					Channel:         channel,
					BroadcasterType: gql.VideoBroadcastKind(flag.filterVideosBy),
					VideoSort:       gql.VideoSort(flag.sortVideosBy),
				})
			if err != nil {
				return err
			}
			for _, vod := range data.User.Videos.Edges {
				*args = append(*args, vod.Node.ID)
			}
		}

		if flag.limitClips > 0 {
			data, err := gqlClient.ClipsCardsUser(ctx, gql.ClipsCardsUserArgs{
				Channel: channel,
				Limit:   flag.limitClips,
				Filter:  gql.CriteriaFilter(flag.filterClipsBy),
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
	l *slog.Logger,
	template *downloader.FilenameTemplate,
	args []string,
) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	parseUnit := cli.ParseUnit{
		Inputs:  args,
		Quality: flag.quality,
		Start:   flag.start,
		End:     flag.end,
		Path:    flag.path,
		Output:  flag.output,
	}

	gqlClient := gql.New(httpClient)

	if err := collectChannelUnits(ctx, gqlClient, &parseUnit.Inputs); err != nil {
		return err
	}

	twitchUnits, _, spinnerUnits, err := cli.ParseUnits(parseUnit)
	if err != nil {
		return err
	}

	twitchDl := downloader.New(
		gqlClient,
		httpClient,
		downloader.WithFilenameTemplates(template),
		// downloader.WithLogger(l),
	)

	var spin *spinner.Model
	mainGroup, ctx := errgroup.WithContext(ctx)

	// output is set to stdout
	// stdout needs to be available only for video bytes. spinner and log would corrupt the video
	if flag.output != "-" && cfg.Downloader.Spinner.Enabled && len(spinnerUnits) > 0 {
		spin = spinner.New(spinnerUnits)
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
				if flag.watch {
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

func getLogger() (*slog.Logger, *os.File, error) {
	var f *os.File
	l := slog.New(slog.DiscardHandler)
	if flag.verbose > 0 {
		logW := os.Stderr
		if flag.logFile {
			var err error
			f, err = config.OpenFileLogger()
			if err != nil {
				return nil, nil, err
			}
			logW = f
		}
		l = logger.New(logW, flag.verbose)
	}
	return l, f, nil
}

func getFilenameTemplates(cfg config.Config) *downloader.FilenameTemplate {
	templates := downloader.DefaultFilenameTemplates()
	if cfg.Downloader.NamingTemplates != nil {
		if cfg.Downloader.NamingTemplates.Clip != "" {
			templates.Clip = cfg.Downloader.NamingTemplates.Clip
		}
		if cfg.Downloader.NamingTemplates.Stream != "" {
			templates.Stream = cfg.Downloader.NamingTemplates.Stream
		}
		if cfg.Downloader.NamingTemplates.Video != "" {
			templates.Video = cfg.Downloader.NamingTemplates.Video
		}
	}
	if flag.output != "" && flag.output != "-" {
		templates.Clip = flag.output
		templates.Video = flag.output
		templates.Stream = flag.output
	}
	return templates
}

func runDownloadCmd(args []string) error {
	cfg, err := config.Get()
	if err != nil {
		return err
	}

	l, f, err := getLogger()
	if err != nil {
		return err
	}
	if f != nil {
		defer f.Close()
	}

	if flag.path == "" {
		flag.path = cfg.Downloader.Path
	}

	templates := getFilenameTemplates(*cfg)

	httpClient := &http.Client{
		Transport: httputil.NewBrowserTransport(
			http.DefaultTransport,
			httputil.WithBrowserMimic(),
			httputil.WithLog(l),
		),
	}

	return runProcess(cfg, httpClient, l, templates, args)
}

var cmd = &cobra.Command{
	Use:   "download",
	Short: "Download Twitch livestreams, VODs and clips",
	Long: `Download Twitch livestreams, VODs and clips.

Inputs can be channel names, VOD IDs, clip slugs, twitch.tv URLs, or usher and
media playlist (.m3u8) URLs. Several inputs are downloaded at the same time.

Files are saved in --path, named by the templates from config, or by --output.
If the requested quality isn't available, the next lower one is used.`,
	Example: `  twitch download ohnepixel
  twitch download 2958519273 -q 720p60 -s 1h -e 1h30m
  twitch download https://www.twitch.tv/xqc/clip/<slug>
  twitch download --channels=ohnepixel --limit-videos=5 --limit-clips=10
  twitch download 2958519273 -o - | mpv -`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDownloadCmd(args); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	flagset := cmd.PersistentFlags()
	flagset.StringVarP(&flag.path, "path", "p", "", "`directory` to save downloads in (default: path from config)")
	flagset.StringVarP(&flag.output, "output", "o", "", "filename `template`, relative to --path, or '-' to write media to stdout (default: templates from config)\n"+
		"placeholders: {channel} {title} {id} {quality} {date} {time} {current_date} {clipper} {stream_id}\n"+
		"file extension is added automatically, example: \"{channel}/{date}_{title}\"")
	flagset.StringVarP(&flag.quality, "quality", "q", "", "quality for units")
	flagset.DurationVarP(&flag.start, "start", "s", 0, "start timestamp for VOD units (default: 0)")
	flagset.DurationVarP(&flag.end, "end", "e", 0, "end timestamp for VOD units (default: 0)")
	flagset.BoolVarP(&flag.watch, "watch", "w", false, "watch Twitch channels and automatically start recording when livestreams go online; can be used as a background process")
	flagset.CountVarP(&flag.verbose, "v", "v", "print logs to stderr instead of showing the spinner")
	flagset.BoolVar(&flag.logFile, "log-file", false, "store logs in a file: useful for debugging and tracking http requests")
	flagset.IntVarP(&flag.threads, "threads", "t", 0, "")
	// flagset.StringVar(&resume_download, "resume", false, "first check selected output dir,")
	flagset.StringSliceVar(&flag.channels, "channels", []string{}, "download from these channels, comma-separated (use with --limit-videos and --limit-clips)")
	flagset.IntVar(&flag.limitClips, "limit-clips", 0, "limit number of clips for specified channel: default 0, max 100")
	flagset.IntVar(&flag.limitVideos, "limit-videos", 0, "limit number of videos for specified channel: default 0, max 100")
	flagset.StringVar(&flag.filterClipsBy, "filter-clips-by", "", "filter clips by: last_day, last_week, last_month, all_time. default is 'last_day'")
	flagset.StringVar(&flag.sortVideosBy, "sort-videos-by", "", "sort videos by: time, views. default is 'time'")
	flagset.StringVar(&flag.filterVideosBy, "filter-videos-by", "", "filter videos by: archive (past broadcasts), highlight, upload. default is 'archive'")
	rootCmd.AddCommand(cmd)
}
