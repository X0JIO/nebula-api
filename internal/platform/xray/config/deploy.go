package config

import "context"

type ClientProvider interface {
	ListClients(
		ctx context.Context,
	) ([]Client, error)
}

type RealityServer struct {
	Port       int
	PrivateKey string
	ShortID    string
}

type RealityServerProvider interface {
	ActiveRealityServer(
		ctx context.Context,
	) (RealityServer, error)
}

type Deployer struct {
	generator *Generator

	writer interface {
		Save(
			ctx context.Context,
			data []byte,
		) error
	}

	clients ClientProvider
}

func NewDeployer(
	generator *Generator,
	writer interface {
		Save(context.Context, []byte) error
	},
	clients ClientProvider,
) *Deployer {

	return &Deployer{
		generator: generator,
		writer:    writer,
		clients:   clients,
	}
}

func (d *Deployer) Deploy(
	ctx context.Context,
) error {

	if provider, ok := d.clients.(RealityServerProvider); ok {
		server, err := provider.ActiveRealityServer(ctx)
		if err != nil {
			return err
		}

		d.generator.ConfigureReality(
			server.PrivateKey,
			server.ShortID,
			server.Port,
		)
	}

	clients, err := d.clients.ListClients(ctx)

	if err != nil {
		return err
	}

	data, err := d.generator.Generate(
		clients,
	)

	if err != nil {
		return err
	}

	if err := d.writer.Save(
		ctx,
		data,
	); err != nil {
		return err
	}

	return nil
}
