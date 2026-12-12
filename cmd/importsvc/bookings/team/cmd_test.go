//nolint:funlen,whitespace // ignore function length for test functions
package team

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	importv1 "buf.build/gen/go/srlmgr/api/protocolbuffers/go/backend/import/v1"
)

type mockImportClient struct {
	computeTeamContributions func(
		context.Context,
		*importv1.ComputeTeamContributionsRequest,
	) (*importv1.ComputeTeamContributionsResponse, error)
}

func (m *mockImportClient) ComputeTeamContributions(
	ctx context.Context,
	req *importv1.ComputeTeamContributionsRequest,
) (*importv1.ComputeTeamContributionsResponse, error) {
	if m.computeTeamContributions != nil {
		return m.computeTeamContributions(ctx, req)
	}

	resp := &importv1.ComputeTeamContributionsResponse{}
	resp.SetCreatedEntries(3)
	return resp, nil
}

func TestResolveCommand_Scope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		runner     resolveCommand
		checkScope func(*testing.T, *importv1.ComputeTeamContributionsRequest)
	}{
		{
			name: "event id",
			runner: resolveCommand{
				eventID: 42,
			},
			checkScope: func(t *testing.T, req *importv1.ComputeTeamContributionsRequest) {
				t.Helper()
				if req.GetEventId() != 42 {
					t.Errorf("expected event_id=42, got %d", req.GetEventId())
				}
			},
		},
		{
			name: "season id",
			runner: resolveCommand{
				seasonID: 7,
			},
			checkScope: func(t *testing.T, req *importv1.ComputeTeamContributionsRequest) {
				t.Helper()
				if req.GetSeasonId() != 7 {
					t.Errorf("expected season_id=7, got %d", req.GetSeasonId())
				}
			},
		},
		{
			name: "all events",
			runner: resolveCommand{
				allEvents: true,
			},
			checkScope: func(t *testing.T, req *importv1.ComputeTeamContributionsRequest) {
				t.Helper()
				if !req.GetAllEvents() {
					t.Error("expected all_events=true")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var capturedReq *importv1.ComputeTeamContributionsRequest
			tt.runner.out = &bytes.Buffer{}
			tt.runner.importSvc = &mockImportClient{
				computeTeamContributions: func(
					_ context.Context,
					req *importv1.ComputeTeamContributionsRequest,
				) (*importv1.ComputeTeamContributionsResponse, error) {
					capturedReq = req
					resp := &importv1.ComputeTeamContributionsResponse{}
					resp.SetCreatedEntries(3)
					return resp, nil
				},
			}

			if err := tt.runner.run(context.Background()); err != nil {
				t.Fatalf("run returned error: %v", err)
			}
			tt.checkScope(t, capturedReq)
		})
	}
}

func TestResolveCommand_RequiresExactlyOneScope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		runner resolveCommand
	}{
		{name: "none", runner: resolveCommand{}},
		{
			name: "multiple",
			runner: resolveCommand{
				eventID:  42,
				seasonID: 7,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.runner.out = &bytes.Buffer{}
			tt.runner.importSvc = &mockImportClient{}
			err := tt.runner.run(context.Background())
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), "exactly one scope flag") {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestResolveCommand_ServiceError(t *testing.T) {
	t.Parallel()

	runner := &resolveCommand{
		eventID: 42,
		out:     &bytes.Buffer{},
		importSvc: &mockImportClient{
			computeTeamContributions: func(
				context.Context,
				*importv1.ComputeTeamContributionsRequest,
			) (*importv1.ComputeTeamContributionsResponse, error) {
				return nil, errors.New("service error")
			},
		},
	}

	err := runner.run(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "compute team contributions") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolveCommand_OutputResults(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	runner := &resolveCommand{
		allEvents: true,
		out:       &buf,
		importSvc: &mockImportClient{
			computeTeamContributions: func(
				context.Context,
				*importv1.ComputeTeamContributionsRequest,
			) (*importv1.ComputeTeamContributionsResponse, error) {
				success := &importv1.TeamContributionsResult{}
				success.SetEventId(42)
				success.SetCreatedEntries(3)

				failure := &importv1.TeamContributionsResult{}
				failure.SetEventId(43)
				failure.SetCreatedEntries(0)
				failure.SetError("booking calculation failed")

				resp := &importv1.ComputeTeamContributionsResponse{}
				resp.SetCreatedEntries(3)
				resp.SetResults([]*importv1.TeamContributionsResult{success, failure})
				return resp, nil
			},
		},
	}

	if err := runner.run(context.Background()); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	output := buf.String()
	for _, expected := range []string{
		"created_entries=3",
		"EVENT_ID",
		"CREATED_ENTRIES",
		"ERROR",
		"42",
		"3",
		"43",
		"booking calculation failed",
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("expected output to contain %q, got:\n%s", expected, output)
		}
	}
}
