package team

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	importv1 "buf.build/gen/go/srlmgr/api/protocolbuffers/go/backend/import/v1"
	"github.com/spf13/cobra"

	"github.com/srlmgr/cli/cmd/config"
	importclient "github.com/srlmgr/cli/cmd/importsvc/client"
	"github.com/srlmgr/cli/log"
)

//nolint:lll // readability for description
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "create team contributions",
		Long:  "Create team contributions bookings via backend.import.v1.ImportService.CreateTeamContributions",
		RunE: func(cmd *cobra.Command, args []string) error {
			eventID, err := cmd.Flags().GetUint32("event-id")
			if err != nil {
				return fmt.Errorf("parse event-id flag: %w", err)
			}
			seasonID, err := cmd.Flags().GetUint32("season-id")
			if err != nil {
				return fmt.Errorf("parse season-id flag: %w", err)
			}
			allEvents, err := cmd.Flags().GetBool("all")
			if err != nil {
				return fmt.Errorf("parse all flag: %w", err)
			}
			logger := log.GetFromContext(cmd.Context()).Named("rpc")

			runner := &resolveCommand{
				eventID:   eventID,
				seasonID:  seasonID,
				allEvents: allEvents,
				out:       cmd.OutOrStdout(),
				importSvc: importclient.NewImportServiceClient(
					config.APIAddr, config.APIToken, logger,
				),
			}
			return runner.run(cmd.Context())
		},
	}

	cmd.Flags().Uint32("event-id", 0, "ID of the event to create bookings for")
	cmd.Flags().Uint32("season-id", 0, "ID of the season to create bookings for")
	cmd.Flags().Bool("all", false, "Create bookings for all events")

	return cmd
}

type importClient interface {
	ComputeTeamContributions(
		context.Context, *importv1.ComputeTeamContributionsRequest,
	) (*importv1.ComputeTeamContributionsResponse, error)
}

type resolveCommand struct {
	eventID   uint32
	seasonID  uint32
	allEvents bool
	out       io.Writer
	importSvc importClient
}

//nolint:gocyclo,funlen // ignore cyclomatic complexity for run method
func (c *resolveCommand) run(ctx context.Context) error {
	scopeFlags := 0
	if c.eventID != 0 {
		scopeFlags++
	}
	if c.seasonID != 0 {
		scopeFlags++
	}
	if c.allEvents {
		scopeFlags++
	}
	if scopeFlags != 1 {
		return fmt.Errorf(
			"exactly one scope flag must be specified (--event-id, --season-id, or --all)",
		)
	}

	req := &importv1.ComputeTeamContributionsRequest{}
	switch {
	case c.eventID != 0:
		req.SetEventId(c.eventID)
	case c.seasonID != 0:
		req.SetSeasonId(c.seasonID)
	case c.allEvents:
		req.SetAllEvents(true)
	}

	resp, err := c.importSvc.ComputeTeamContributions(ctx, req)
	if err != nil {
		return fmt.Errorf("compute team contributions booking entries: %w", err)
	}

	if _, err = fmt.Fprintf(
		c.out,
		"Computed team contributions booking entries: created_entries=%d\n",
		resp.GetCreatedEntries(),
	); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	results := resp.GetResults()
	if len(results) == 0 {
		return nil
	}

	w := tabwriter.NewWriter(c.out, 0, 0, 2, ' ', 0)
	if _, err = fmt.Fprintln(w, "EVENT_ID\tCREATED_ENTRIES\tERROR"); err != nil {
		return fmt.Errorf("write team contributions result header: %w", err)
	}
	for _, result := range results {
		if result == nil {
			continue
		}
		if _, err = fmt.Fprintf(
			w,
			"%d\t%d\t%s\n",
			result.GetEventId(),
			result.GetCreatedEntries(),
			result.GetError(),
		); err != nil {
			return fmt.Errorf("write team contributions result: %w", err)
		}
	}
	if err = w.Flush(); err != nil {
		return fmt.Errorf("write team contributions results: %w", err)
	}

	return nil
}
