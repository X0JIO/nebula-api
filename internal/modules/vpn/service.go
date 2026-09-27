package vpn

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/X0JIO/nebula-api/internal/modules/vpn/generator"
	"github.com/X0JIO/nebula-api/internal/modules/vpn/provision"
	"github.com/X0JIO/nebula-api/internal/modules/vpn/server"
	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/X0JIO/nebula-api/internal/shared/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	repo         vpnRepository
	sync         *SyncService
	provision    vpnProvisioner
	reconciler   vpnReconciler
	serverRepo   vpnServerRepository
	users        vpnUserProvider
	tokenRotator interface {
		RotateSubscriptionToken(context.Context, string, string) (db.VpnUser, error)
	}
}

type vpnRepository interface {
	GetVPNUser(ctx context.Context, userID string) (db.VpnUser, error)

	GetVPNDevice(
		ctx context.Context,
		id pgtype.UUID,
		vpnUserID pgtype.UUID,
	) (db.VpnDevice, error)

	GetActiveVPNEntitlement(
		ctx context.Context,
		userID string,
	) (db.VpnEntitlement, error)

	CountActiveVPNDevices(
		ctx context.Context,
		userID string,
	) (int64, error)

	CreateVPNUser(
		ctx context.Context,
		userID string,
		userUUID string,
		privateKey string,
		publicKey string,
		shortID string,
		subscriptionToken string,
	) (db.VpnUser, error)

	SaveVPNConfig(
		ctx context.Context,
		params db.SaveVPNConfigParams,
	) (db.VpnConfig, error)

	ListVPNConfigs(
		ctx context.Context,
		vpnUserID pgtype.UUID,
	) ([]db.VpnConfig, error)

	DeleteVPNConfigsByUser(
		ctx context.Context,
		vpnUserID pgtype.UUID,
	) error

	DeleteVPNConfigsByDevice(
		ctx context.Context,
		deviceID pgtype.UUID,
	) error

	DeleteVPNUser(
		ctx context.Context,
		userID pgtype.UUID,
	) error

	GetVPNUserBySubscription(
		ctx context.Context,
		token string,
	) (db.VpnUser, error)

	CreateVPNDevice(
		ctx context.Context,
		params db.CreateVPNDeviceParams,
	) (db.VpnDevice, error)

	ListVPNDevices(
		ctx context.Context,
		vpnUserID pgtype.UUID,
	) ([]db.VpnDevice, error)

	RevokeVPNDevice(
		ctx context.Context,
		id pgtype.UUID,
	) error

	DeleteVPNDevice(
		ctx context.Context,
		id pgtype.UUID,
	) error
}

type vpnServerRepository interface {
	GetActive(ctx context.Context) (db.VpnServer, error)
}

type vpnUserProvider interface {
	GetByID(
		ctx context.Context,
		id string,
	) (db.User, error)
}

type vpnProvisioner interface {
	Add(
		ctx context.Context,
		protocol string,
		uuid string,
		email string,
	) error
}

type vpnReconciler interface {
	Sync(ctx context.Context) error
}

func NewService(
	repo *Repository,
	sync *SyncService,
	provision *provision.Service,
	reconciler vpnReconciler,
	serverRepo *server.Repository,
	users vpnUserProvider,
) *Service {
	return &Service{
		repo:         repo,
		sync:         sync,
		provision:    provision,
		reconciler:   reconciler,
		serverRepo:   serverRepo,
		users:        users,
		tokenRotator: repo,
	}
}

func (s *Service) RotateSubscriptionToken(ctx context.Context, userID string) (string, error) {
	if _, err := s.requireActiveVPNAccess(ctx, userID); err != nil {
		return "", err
	}
	if s.tokenRotator == nil {
		return "", errors.New("subscription token rotation is unavailable")
	}
	token := uuid.NewString()
	if _, err := s.tokenRotator.RotateSubscriptionToken(ctx, userID, token); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Provision(
	ctx context.Context,
	userID string,
	req ProvisionRequest,
) (*ProvisionResponse, error) {

	protocol := req.Protocol
	if protocol == "" {
		protocol = "vless"
	}

	entitlement, err := s.requireActiveVPNAccess(ctx, userID)
	if err != nil {
		return nil, err
	}

	vpnUser, err := s.ensureVPNUser(
		ctx,
		userID,
		protocol,
		false,
	)
	if err != nil {
		return nil, err
	}

	deviceID := req.DeviceID
	if deviceID == "" {
		if err := s.ensureDeviceSlot(ctx, userID, entitlement); err != nil {
			return nil, err
		}

		device, err := s.repo.CreateVPNDevice(
			ctx,
			db.CreateVPNDeviceParams{
				VpnUserID:   vpnUser.ID,
				Name:        defaultDeviceName(req.Name),
				Platform:    defaultDevicePlatform(req.Platform),
				DeviceToken: uuid.New().String(),
			},
		)
		if err != nil {
			return nil, err
		}

		deviceID = device.ID.String()
	}

	cfg, err := s.CreateConfig(
		ctx,
		userID,
		deviceID,
		protocol,
	)
	if err != nil {
		return nil, err
	}

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return nil, err
		}
	}

	vpnUser, err = s.repo.GetVPNUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &ProvisionResponse{
		Protocol:          cfg.Protocol,
		DeviceID:          deviceID,
		UUID:              vpnUser.Uuid,
		PublicKey:         vpnUser.PublicKey,
		ShortID:           vpnUser.ShortID,
		SubscriptionToken: vpnUser.SubscriptionToken,
		Subscription:      "/api/v1/subscription/" + vpnUser.SubscriptionToken,
		Config:            cfg.Config,
	}, nil
}

func defaultDeviceName(name string) string {
	if name != "" {
		return name
	}

	return "Default device"
}

func defaultDevicePlatform(platform string) string {
	if platform != "" {
		return platform
	}

	return "unknown"
}

func (s *Service) requireActiveVPNAccess(
	ctx context.Context,
	userID string,
) (db.VpnEntitlement, error) {

	entitlement, err := s.repo.GetActiveVPNEntitlement(
		ctx,
		userID,
	)
	if err != nil {
		return db.VpnEntitlement{}, apperrors.ErrVPNAccessRequired
	}

	return entitlement, nil
}

func (s *Service) ensureDeviceSlot(
	ctx context.Context,
	userID string,
	entitlement db.VpnEntitlement,
) error {

	activeDevices, err := s.repo.CountActiveVPNDevices(
		ctx,
		userID,
	)
	if err != nil {
		return err
	}

	if activeDevices >= int64(entitlement.MaxDevices) {
		return apperrors.ErrVPNDeviceLimit
	}

	return nil
}

func (s *Service) ensureVPNUser(
	ctx context.Context,
	userID string,
	protocol string,
	provisionXray bool,
) (db.VpnUser, error) {

	vpnUser, err := s.repo.GetVPNUser(ctx, userID)
	if err == nil {
		return vpnUser, nil
	}

	identity, err := generator.GenerateIdentity()
	if err != nil {
		return db.VpnUser{}, err
	}

	vpnUser, err = s.repo.CreateVPNUser(
		ctx,
		userID,
		identity.UserUUID,
		identity.RealityPrivateKey,
		identity.RealityPublicKey,
		identity.RealityShortID,
		identity.SubscriptionToken,
	)
	if err != nil {
		return db.VpnUser{}, err
	}

	if !provisionXray {
		return vpnUser, nil
	}

	user, err := s.users.GetByID(
		ctx,
		userID,
	)
	if err != nil {
		return db.VpnUser{}, err
	}

	if err := s.provision.Add(
		ctx,
		protocol,
		identity.UserUUID,
		user.Email,
	); err != nil {
		return db.VpnUser{}, err
	}

	return vpnUser, nil
}

func (s *Service) CreateConfig(
	ctx context.Context,
	userID string,
	deviceID string,
	protocol string,
) (*CreateConfigResponse, error) {

	if protocol == "" {
		return nil, apperrors.ErrProtocolRequired
	}

	if _, err := s.requireActiveVPNAccess(ctx, userID); err != nil {
		return nil, err
	}

	vpnServer, err := s.serverRepo.GetActive(ctx)

	if err != nil {
		return nil, err
	}

	vpnUser, err := s.ensureVPNUser(
		ctx,
		userID,
		protocol,
		true,
	)
	if err != nil {
		return nil, err
	}

	identity := &generator.Identity{
		UserUUID:          vpnUser.Uuid,
		SubscriptionToken: vpnUser.SubscriptionToken,
		RealityPrivateKey: vpnUser.PrivateKey,
		RealityPublicKey:  vpnUser.PublicKey,
		RealityShortID:    vpnUser.ShortID,
	}

	var config string

	serverEndpoint := generator.ServerEndpoint{
		Host: vpnServer.Host,
		Port: int(vpnServer.Port),
	}

	if vpnServer.PublicKey.Valid {
		serverEndpoint.PublicKey = vpnServer.PublicKey.String
	}

	if vpnServer.ShortID.Valid {
		serverEndpoint.ShortID = vpnServer.ShortID.String
	}

	switch protocol {

	case "vless":
		config = generator.GenerateVLESS(
			identity,
			serverEndpoint,
		)

	case "reality":
		config = generator.GenerateReality(
			identity,
			serverEndpoint,
		)

	case "vmess":
		config = generator.GenerateVMess(
			identity,
			serverEndpoint,
		)

	case "trojan":
		config = generator.GenerateTrojan(
			identity,
			serverEndpoint,
		)

	case "shadowsocks":
		config = generator.GenerateShadowsocks(
			identity,
			serverEndpoint,
		)

	default:
		return nil, apperrors.ErrUnsupportedProtocol
	}

	deviceUUID, err := parseUUID(deviceID)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.GetVPNDevice(
		ctx,
		deviceUUID,
		vpnUser.ID,
	)

	if err != nil {
		return nil, err
	}

	cfg, err := s.repo.SaveVPNConfig(
		ctx,
		db.SaveVPNConfigParams{
			VpnUserID: vpnUser.ID,
			DeviceID:  deviceUUID,
			Protocol:  protocol,
			Config:    config,
		},
	)

	if err != nil {
		return nil, err
	}

	return &CreateConfigResponse{
		ID:       cfg.ID.String(),
		Protocol: cfg.Protocol,
		Config:   cfg.Config,
	}, nil
}

func (s *Service) ListConfigs(
	ctx context.Context,
	userID string,
) (*ConfigResponse, error) {

	if _, err := s.requireActiveVPNAccess(ctx, userID); err != nil {
		return nil, err
	}

	vpnUser, err := s.repo.GetVPNUser(ctx, userID)
	if err != nil {
		return nil, apperrors.ErrVPNUserNotFound
	}

	configs, err := s.repo.ListVPNConfigs(
		ctx,
		vpnUser.ID,
	)
	if err != nil {
		return nil, err
	}

	resp := &ConfigResponse{}

	for _, cfg := range configs {

		switch cfg.Protocol {

		case "vless":
			resp.VLESS = cfg.Config

		case "reality":
			resp.Reality = cfg.Config

		case "vmess":
			resp.VMess = cfg.Config

		case "trojan":
			resp.Trojan = cfg.Config

		case "shadowsocks":
			resp.Shadowsocks = cfg.Config
		}
	}

	return resp, nil
}

func (s *Service) Subscription(
	ctx context.Context,
	userID string,
) (string, error) {

	if _, err := s.requireActiveVPNAccess(ctx, userID); err != nil {
		return "", err
	}

	vpnUser, err := s.repo.GetVPNUser(ctx, userID)
	if err != nil {
		return "", err
	}

	configs, err := s.repo.ListVPNConfigs(
		ctx,
		vpnUser.ID,
	)
	if err != nil {
		return "", err
	}

	var (
		vless       string
		reality     string
		vmess       string
		trojan      string
		shadowsocks string
	)

	for _, cfg := range configs {

		switch cfg.Protocol {

		case "vless":
			vless = cfg.Config

		case "reality":
			reality = cfg.Config

		case "vmess":
			vmess = cfg.Config

		case "trojan":
			trojan = cfg.Config

		case "shadowsocks":
			shadowsocks = cfg.Config
		}
	}

	return generator.GenerateSubscription(
		vless,
		reality,
		vmess,
		trojan,
		shadowsocks,
	), nil
}

func (s *Service) SubscriptionBase64(
	ctx context.Context,
	userID string,
) (string, error) {

	if _, err := s.requireActiveVPNAccess(ctx, userID); err != nil {
		return "", err
	}

	vpnUser, err := s.repo.GetVPNUser(ctx, userID)
	if err != nil {
		return "", err
	}

	configs, err := s.repo.ListVPNConfigs(
		ctx,
		vpnUser.ID,
	)
	if err != nil {
		return "", err
	}

	var (
		vless       string
		reality     string
		vmess       string
		trojan      string
		shadowsocks string
	)

	for _, cfg := range configs {

		switch cfg.Protocol {

		case "vless":
			vless = cfg.Config

		case "reality":
			reality = cfg.Config

		case "vmess":
			vmess = cfg.Config

		case "trojan":
			trojan = cfg.Config

		case "shadowsocks":
			shadowsocks = cfg.Config
		}
	}

	return generator.GenerateSubscriptionBase64(
		vless,
		reality,
		vmess,
		trojan,
		shadowsocks,
	), nil
}

func (s *Service) PublicSubscription(
	ctx context.Context,
	token string,
) (string, error) {

	vpnUser, err := s.repo.GetVPNUserBySubscription(
		ctx,
		token,
	)

	if err != nil {
		return "", err
	}

	if _, err := s.requireActiveVPNAccess(
		ctx,
		vpnUser.UserID.String(),
	); err != nil {
		return "", err
	}

	configs, err := s.repo.ListVPNConfigs(
		ctx,
		vpnUser.ID,
	)

	if err != nil {
		return "", err
	}

	var (
		vless       string
		reality     string
		vmess       string
		trojan      string
		shadowsocks string
	)

	for _, cfg := range configs {

		switch cfg.Protocol {

		case "vless":
			vless = cfg.Config

		case "reality":
			reality = cfg.Config

		case "vmess":
			vmess = cfg.Config

		case "trojan":
			trojan = cfg.Config

		case "shadowsocks":
			shadowsocks = cfg.Config
		}
	}

	return generator.GenerateSubscription(
		vless,
		reality,
		vmess,
		trojan,
		shadowsocks,
	), nil
}

func (s *Service) PublicSubscriptionBase64(
	ctx context.Context,
	token string,
) (string, error) {

	sub, err := s.PublicSubscription(
		ctx,
		token,
	)

	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(
		[]byte(sub),
	), nil
}

func (s *Service) DeleteAccount(
	ctx context.Context,
	userID string,
) error {

	vpnUser, err := s.repo.GetVPNUser(
		ctx,
		userID,
	)

	if err != nil {
		return apperrors.ErrVPNUserNotFound
	}

	err = s.repo.DeleteVPNConfigsByUser(
		ctx,
		vpnUser.ID,
	)

	if err != nil {
		return err
	}

	userUUID, err := parseUUID(userID)

	if err != nil {
		return err
	}

	err = s.repo.DeleteVPNUser(
		ctx,
		userUUID,
	)

	if err != nil {
		return err
	}

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) GetAccount(
	ctx context.Context,
	userID string,
) (*VPNAccountResponse, error) {

	vpnUser, err := s.repo.GetVPNUser(
		ctx,
		userID,
	)

	if err != nil {
		return nil, apperrors.ErrVPNUserNotFound
	}

	return &VPNAccountResponse{
		ID:                vpnUser.ID.String(),
		UUID:              vpnUser.Uuid,
		SubscriptionToken: vpnUser.SubscriptionToken,
		PublicKey:         vpnUser.PublicKey,
		ShortID:           vpnUser.ShortID,
		CreatedAt:         vpnUser.CreatedAt.Time,
	}, nil
}

func (s *Service) GetDevice(
	ctx context.Context,
	userID string,
	deviceID string,
) (db.VpnDevice, error) {

	vpnUser, err := s.repo.GetVPNUser(
		ctx,
		userID,
	)
	if err != nil {
		return db.VpnDevice{}, err
	}

	deviceUUID, err := parseUUID(deviceID)
	if err != nil {
		return db.VpnDevice{}, err
	}

	return s.repo.GetVPNDevice(
		ctx,
		deviceUUID,
		vpnUser.ID,
	)
}
