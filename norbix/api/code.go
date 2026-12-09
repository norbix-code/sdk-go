// Hand-written, not generated (gateway campaign audit/workflows).
//
// Written in the shape of the other modules (payments.go); the request and
// response types are the generated dtos (GetCodeWorkflowWaitingRuns,
// ResumeCodeWorkflowRun, WorkflowRunsResponse, WorkflowRunResponse,
// CodeWorkflowResumeLinkResponse, …).

package api

import (
	"context"

	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// CodeModule groups the Code endpoints on the API: the workflow (beta) routes
// an app user needs to answer a waiting run — the inbox of runs waiting on
// them, the resume by run id and the signed resume link from a notification —
// and the run routes an app's backend calls on the API host: start a run,
// list a workflow's runs, read a run and its log lines, resume by key, retry
// a failed step, stop a run (the api twins of the hub routes, as in sdk-ts).
// Workflows are in beta; bugs may occur. It also calls an installed
// Marketplace function as the signed-in project user
// (InvokeMarketplaceFunction). Path ids are positional arguments; leave them
// out of req.
type CodeModule struct{ t *transport.Transport }

// Beta: GetCodeWorkflowWaitingRuns performs GET /{version}/code/workflows/runs (scope: project).
// Query: status? (default waiting), waitingKind?, assignee? ("me" or a usr_ id), workflowId?, key?,
// pageSize?, startingAfter?, endingBefore?. The inbox of runs waiting on a person (dtos.WorkflowRunsResponse).
func (m *CodeModule) GetCodeWorkflowWaitingRuns(ctx context.Context, req map[string]any, out any) error {
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs",
		Method:     "GET",
		PathParams: nil,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: ResumeCodeWorkflowRun performs POST /{version}/code/workflows/runs/{RunId}/resume (scope: project).
// Body: stepId?, decision? ("approved" | "rejected"), payload?. Answers dtos.WorkflowRunResponse.
// A group approval (a wait step with `require`) records the caller's answer and
// answers the run still "waiting" until enough assignees answered: read
// Run.WaitingOn[].Answers. A second answer by the same person is CM-ERRORS-WORKFLOWS-016.
func (m *CodeModule) ResumeCodeWorkflowRun(ctx context.Context, runId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"RunId": runId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs/{RunId}/resume",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: OpenCodeWorkflowResumeLink performs GET /{version}/code/workflows/resume/{Token} (scope: optional — public; the signed token in the link is the key, so no API key or session is needed).
// Checks a signed resume link and shows what it would do; nothing changes.
// Answers dtos.CodeWorkflowResumeLinkResponse.
func (m *CodeModule) OpenCodeWorkflowResumeLink(ctx context.Context, token string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"Token": token,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/resume/{Token}",
		Method:     "GET",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeOptional,
	}, out)
}

// Beta: UseCodeWorkflowResumeLink performs POST /{version}/code/workflows/resume/{Token} (scope: optional — public; the signed token in the link is the key, so no API key or session is needed).
// Answers a signed resume link: resumes the run as the link's assignee. Answers dtos.WorkflowRunResponse.
func (m *CodeModule) UseCodeWorkflowResumeLink(ctx context.Context, token string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"Token": token,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/resume/{Token}",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeOptional,
	}, out)
}

// Beta: InvokeCodeWorkflow performs POST /{version}/code/workflows/{Id}/invoke (scope: project).
// Body: payload?, waitSeconds? (0–30), runVersion? ("draft" or a version number as a string).
// Answers dtos.InvokeCodeWorkflowResponse; a run that is not finished answers 202 with its runId.
func (m *CodeModule) InvokeCodeWorkflow(ctx context.Context, id string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"Id": id,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/{Id}/invoke",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: GetCodeWorkflowRuns performs GET /{version}/code/workflows/{Id}/runs (scope: project).
// Query: status?, from?, to?, workflowVersion? (runs of one published version), pageSize?,
// startingAfter?, endingBefore?. Answers dtos.WorkflowRunsResponse, newest first.
func (m *CodeModule) GetCodeWorkflowRuns(ctx context.Context, id string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"Id": id,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/{Id}/runs",
		Method:     "GET",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: GetCodeWorkflowRun performs GET /{version}/code/workflows/runs/{RunId} (scope: project).
// Answers dtos.WorkflowRunResponse: the run header and every step execution.
func (m *CodeModule) GetCodeWorkflowRun(ctx context.Context, runId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"RunId": runId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs/{RunId}",
		Method:     "GET",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: GetCodeWorkflowRunLogs performs GET /{version}/code/workflows/runs/{RunId}/logs (scope: project).
// Query: stepId?, level?, pageSize?, startingAfter?, endingBefore?. Answers dtos.WorkflowRunLogsResponse.
func (m *CodeModule) GetCodeWorkflowRunLogs(ctx context.Context, runId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"RunId": runId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs/{RunId}/logs",
		Method:     "GET",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: ResumeCodeWorkflowRunByKey performs POST /{version}/code/workflows/{Id}/resume (scope: project).
// Body: key, stepId?, decision? ("approved" | "rejected"), payload?. Answers dtos.WorkflowRunResponse.
func (m *CodeModule) ResumeCodeWorkflowRunByKey(ctx context.Context, id string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"Id": id,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/{Id}/resume",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: RetryCodeWorkflowRunStep performs POST /{version}/code/workflows/runs/{RunId}/retry (scope: project).
// Body: stepId? (the failed step by default). Answers dtos.WorkflowRunResponse.
func (m *CodeModule) RetryCodeWorkflowRunStep(ctx context.Context, runId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"RunId": runId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs/{RunId}/retry",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// Beta: CancelCodeWorkflowRun performs POST /{version}/code/workflows/runs/{RunId}/cancel (scope: project).
// Body: reason?. Stops a running or waiting run. Answers dtos.WorkflowRunResponse.
func (m *CodeModule) CancelCodeWorkflowRun(ctx context.Context, runId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"RunId": runId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/workflows/runs/{RunId}/cancel",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}

// InvokeMarketplaceFunction performs POST /{version}/code/marketplace/functions/{FunctionViewId}/invoke (scope: project).
// Calls an installed Marketplace function by its func_… id as the signed-in
// project user (one of their roles holds marketplace:execute on the function or
// its connection) and answers in the same request:
// dtos.InvokeMarketplaceFunctionResponse { isSuccess, output, vendorRequestId }.
// Body: payload (the function's input). A built-in can limit how often one
// user calls it: over the limit the call fails with a *errors.RateLimitError
// (HTTP 429, Code CM-ERRORS-MARKETPLACE-055, RetryAfterSeconds from
// Retry-After). The POST is never resent.
func (m *CodeModule) InvokeMarketplaceFunction(ctx context.Context, functionViewId string, req map[string]any, out any) error {
	pathParams := map[string]string{
		"FunctionViewId": functionViewId,
	}
	return m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/code/marketplace/functions/{FunctionViewId}/invoke",
		Method:     "POST",
		PathParams: pathParams,
		Body:       req,
		Scope:      transport.ScopeProject,
	}, out)
}
