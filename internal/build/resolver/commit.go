package resolver

import (
	"context"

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

		// Ask the API to filter by commit directly
		opts := &buildkite.BuildsListOptions{
			ListOptions: buildkite.ListOptions{PerPage: 1, Page: 1},
			Commit:      commit,
		}
		for _, opt := range listOpts {
			if err := opt(opts); err != nil {
				return nil, err
			}
		}

		org := f.Config.OrganizationSlug()
		builds, _, err := f.RestAPIClient.Builds.ListByPipeline(ctx, org, pipeline.Name, opts)
		if err != nil {
			return nil, err
		}
		if len(builds) == 0 {
			return nil, nil
		}
		// Return the most recent build for this commit
		return &build.Build{Organization: org, Pipeline: pipeline.Name, BuildNumber: builds[0].Number}, nil
	}
}
