package team

import (
	"context"
	"fmt"
	"io"

	importv1 "buf.build/gen/go/srlmgr/api/protocolbuffers/go/backend/import/v1"
	"github.com/spf13/cobra"

	"github.com/srlmgr/cli/cmd/config"
	importclient "github.com/srlmgr/cli/cmd/importsvc/client"
	"github.com/srlmgr/cli/cmd/support"
	"github.com/srlmgr/cli/log"
)

//nolint:lll // readability for description
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "create team contributions",
		Long:  "Create team contributions bookings via backend.import.v1.ImportService.CreateTeamContributions",
		RunE: func(cmd *cobra.Command, args []string) error {
			r := support.NewResolve(cmd.Context())
			resp, err := r.ResolveEventID(cmd.Flags())
			if err != nil {
				return err
			}
			logger := log.GetFromContext(cmd.Context()).Named("rpc")

			runner := &resolveCommand{
				eventID: resp.EventId,
				out:     cmd.OutOrStdout(),
				importSvc: importclient.NewImportServiceClient(
					config.APIAddr, config.APIToken, logger,
				),
			}
			return runner.run(cmd.Context())
		},
	}

	cmd.Flags().Uint32("event-id", 0, "ID of the event to create bookings for")
	cmd.Flags().Uint32("season-id", 0, "ID of the season to create bookings for")
	cmd.Flags().Uint32("event-no", 0, "Number of the event to create bookings for")

	return cmd
}

type importClient interface {
	ComputeTeamContributions(
		context.Context, *importv1.ComputeTeamContributionsRequest,
	) (*importv1.ComputeTeamContributionsResponse, error)
}

type resolveCommand struct {
	eventID   uint32
	out       io.Writer
	importSvc importClient
}

func (c *resolveCommand) run(ctx context.Context) error {
	resp, err := c.importSvc.ComputeTeamContributions(
		ctx,
		&importv1.ComputeTeamContributionsRequest{
			EventId: c.eventID,
		},
	)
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

	return nil
}
