package resolver

import (
	"context"
	"strings"

	"github.com/buildkite/cli/v3/internal/build"
	"github.com/buildkite/cli/v3/internal/build/resolver/options"
	pipelineResolver "github.com/buildkite/cli/v3/internal/pipeline/resolver"
	"github.com/buildkite/cli/v3/pkg/cmd/factory"
	buildkite "github.com/buildkite/go-buildkite/v4"
)

// ResolveByCommit searches for the most recent build for a pipeline that matches the given commit.
// The commit may be a full SHA or a short prefix; short prefixes will be matched by prefix.
func ResolveByCommit(f *factory.Factory, pipelineRes pipelineResolver.PipelineResolverFn, commit string, listOpts ...options.OptionsFn) BuildResolverFn {
	return func(ctx context.Context) (*build.Build, error) {
		pipeline, err := pipelineRes(ctx)
		if err != nil {
			return nil, err
		}
		if pipeline == nil {
			return nil, nil
		}

		opts := &buildkite.BuildsListOptions{
			ListOptions: buildkite.ListOptions{PerPage: 50, Page: 1},
		}
		for _, opt := range listOpts {
			if err := opt(opts); err != nil {
				return nil, err
			}
		}

		org := f.Config.OrganizationSlug()
		for {
			builds, resp, err := f.RestAPIClient.Builds.ListByPipeline(ctx, org, pipeline.Name, opts)
			if err != nil {
				return nil, err
			}
			for _, b := range builds {
				if b.Commit == commit || strings.HasPrefix(b.Commit, commit) {
					return &build.Build{Organization: org, Pipeline: pipeline.Name, BuildNumber: b.Number}, nil
				}
			}

			// Pagination: advance if there might be more pages
			if resp != nil && resp.NextPage > 0 {
				opts.Page = resp.NextPage
				continue
			}
			if len(builds) == 0 {
				return nil, nil
			}
			// If API doesn't provide NextPage, increment until empty (fallback)
			opts.Page++
		}
	}
}
