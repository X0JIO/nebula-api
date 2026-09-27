package provision

import (
	"context"

	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/X0JIO/nebula-api/internal/platform/xray/config"
)

type DBClientProvider struct {
	queries *db.Queries
}

func NewDBClientProvider(
	queries *db.Queries,
) *DBClientProvider {

	return &DBClientProvider{
		queries: queries,
	}
}

func (p *DBClientProvider) ListClients(
	ctx context.Context,
) ([]config.Client, error) {

	users, err := p.queries.ListVPNUsers(ctx)

	if err != nil {
		return nil, err
	}

	clients := make(
		[]config.Client,
		0,
		len(users),
	)

	for _, user := range users {

		clients = append(
			clients,
			config.Client{
				ID:    user.Uuid,
				Email: user.Uuid,
			},
		)
	}

	return clients, nil
}

func (p *DBClientProvider) ActiveRealityServer(
	ctx context.Context,
) (config.RealityServer, error) {
	server, err := p.queries.GetActiveVPNServer(ctx)
	if err != nil {
		return config.RealityServer{}, err
	}

	result := config.RealityServer{
		Port: int(server.Port),
	}

	if server.PrivateKey.Valid {
		result.PrivateKey = server.PrivateKey.String
	}

	if server.ShortID.Valid {
		result.ShortID = server.ShortID.String
	}

	return result, nil
}
