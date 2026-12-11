/*
Copyright 2026 Oracle and/or its affiliates.
*/

package clients

import (
	"context"

	xpmanaged "github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	ujcontroller "github.com/crossplane/upjet/v2/pkg/controller"
	ujresource "github.com/crossplane/upjet/v2/pkg/resource"
	ujterraform "github.com/crossplane/upjet/v2/pkg/terraform"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type cliTokenSelectionKey struct{}

type cliTokenSelection struct {
	finish func(applied bool)
}

// NewCLIConnector tracks which authentication configuration Upjet has written
// to the workspace, so async operations retain the token they started with.
func NewCLIConnector(kube client.Client, store ujcontroller.Store, setup ujterraform.SetupFn, cfg *ujconfig.Resource, opts ...ujcontroller.Option) xpmanaged.ExternalConnector {
	connector := ujcontroller.NewConnector(kube, cliWorkspaceStore{store}, setup, cfg, opts...)
	return xpmanaged.ExternalConnectorFn(func(ctx context.Context, mg xpresource.Managed) (xpmanaged.ExternalClient, error) {
		return connector.Connect(context.WithValue(ctx, cliTokenSelectionKey{}, &cliTokenSelection{}), mg)
	})
}

type cliWorkspaceStore struct {
	ujcontroller.Store
}

func (s cliWorkspaceStore) Workspace(ctx context.Context, secrets ujresource.SecretClient, tr ujresource.Terraformed, setup ujterraform.Setup, cfg *ujconfig.Resource) (*ujterraform.Workspace, error) {
	workspace, err := s.Store.Workspace(ctx, secrets, tr, setup, cfg)
	if selection, ok := ctx.Value(cliTokenSelectionKey{}).(*cliTokenSelection); ok && selection.finish != nil {
		// Upjet returns the existing workspace with its old handle while an
		// async operation is using it. A new handle is assigned when the
		// configuration is written, even if Terraform init then fails.
		handle, handleErr := setup.Configuration.ToProviderHandle()
		selection.finish(workspace != nil && handleErr == nil && workspace.ProviderHandle == handle)
	}
	return workspace, err
}
