package vpn

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/X0JIO/nebula-api/internal/modules/vpn/generator"
	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/X0JIO/nebula-api/internal/shared/apperrors"
	"github.com/jackc/pgx/v5/pgtype"
)

const testDeviceID = "33333333-3333-3333-3333-333333333333"

type mockVPNRepository struct {
	getVPNUserFn func(
		context.Context,
		string,
	) (db.VpnUser, error)

	getUserEmailFn func(
		context.Context,
		string,
	) (string, error)

	getVPNDeviceFn func(
		context.Context,
		pgtype.UUID,
		pgtype.UUID,
	) (db.VpnDevice, error)

	getActiveVPNEntitlementFn func(
		context.Context,
		string,
	) (db.VpnEntitlement, error)

	countActiveVPNDevicesFn func(
		context.Context,
		string,
	) (int64, error)

	getVPNDeviceFunc func(
		ctx context.Context,
		id pgtype.UUID,
	) (db.VpnDevice, error)

	createVPNUserFn func(
		context.Context,
		string,
		string,
		string,
		string,
		string,
		string,
	) (db.VpnUser, error)

	saveVPNConfigFn func(
		context.Context,
		db.SaveVPNConfigParams,
	) (db.VpnConfig, error)

	getUserEmailCalls  int
	getVPNUserCalls    int
	createVPNUserCalls int
	saveVPNConfigCalls int

	lastSaveParams   db.SaveVPNConfigParams
	subscriptionUser db.VpnUser

	DeleteVPNConfigsByUserFunc func(
		ctx context.Context,
		vpnUserID pgtype.UUID,
	) error

	DeleteVPNConfigsByDeviceFunc func(
		ctx context.Context,
		deviceID pgtype.UUID,
	) error

	DeleteVPNUserFunc func(
		ctx context.Context,
		userID pgtype.UUID,
	) error

	CreateVPNDeviceFunc func(
		context.Context,
		db.CreateVPNDeviceParams,
	) (db.VpnDevice, error)

	ListVPNDevicesFunc func(
		context.Context,
		pgtype.UUID,
	) ([]db.VpnDevice, error)

	RevokeVPNDeviceFunc func(
		context.Context,
		pgtype.UUID,
	) error

	DeleteVPNDeviceFunc func(
		context.Context,
		pgtype.UUID,
	) error
}

type mockVPNUserProvider struct{}

func (m *mockVPNUserProvider) GetByID(
	ctx context.Context,
	id string,
) (db.User, error) {

	return db.User{
		Email: "test-user@nebula.local",
	}, nil
}

func (m *mockVPNRepository) GetUserEmail(
	ctx context.Context,
	userID string,
) (string, error) {

	m.getUserEmailCalls++

	if m.getUserEmailFn != nil {
		return m.getUserEmailFn(
			ctx,
			userID,
		)
	}

	return "test-user@nebula.local", nil
}

func (m *mockVPNRepository) GetVPNUser(
	ctx context.Context,
	userID string,
) (db.VpnUser, error) {
	m.getVPNUserCalls++

	if m.getVPNUserFn != nil {
		return m.getVPNUserFn(ctx, userID)
	}

	return db.VpnUser{}, errors.New("GetVPNUser mock not configured")
}

func (m *mockVPNRepository) GetVPNDevice(
	ctx context.Context,
	id pgtype.UUID,
	vpnUserID pgtype.UUID,
) (db.VpnDevice, error) {

	if m.getVPNDeviceFn != nil {
		return m.getVPNDeviceFn(
			ctx,
			id,
			vpnUserID,
		)
	}

	return db.VpnDevice{
		ID:        id,
		VpnUserID: vpnUserID,
		Name:      "test-device",
	}, nil
}

func (m *mockVPNRepository) GetActiveVPNEntitlement(
	ctx context.Context,
	userID string,
) (db.VpnEntitlement, error) {

	if m.getActiveVPNEntitlementFn != nil {
		return m.getActiveVPNEntitlementFn(ctx, userID)
	}

	return db.VpnEntitlement{
		ID:         pgtype.UUID{Bytes: [16]byte{4}, Valid: true},
		UserID:     testVPNUser().UserID,
		Plan:       "pro",
		Status:     "active",
		MaxDevices: 5,
	}, nil
}

func (m *mockVPNRepository) CountActiveVPNDevices(
	ctx context.Context,
	userID string,
) (int64, error) {

	if m.countActiveVPNDevicesFn != nil {
		return m.countActiveVPNDevicesFn(ctx, userID)
	}

	return 0, nil
}

func (m *mockVPNRepository) GetVPNUserBySubscription(
	ctx context.Context,
	token string,
) (db.VpnUser, error) {

	if m.subscriptionUser.ID.Valid {
		return m.subscriptionUser, nil
	}

	return db.VpnUser{}, errors.New("vpn user not found")
}

func (m *mockVPNRepository) DeleteVPNConfigsByDevice(
	ctx context.Context,
	deviceID pgtype.UUID,
) error {

	if m.DeleteVPNConfigsByDeviceFunc != nil {
		return m.DeleteVPNConfigsByDeviceFunc(
			ctx,
			deviceID,
		)
	}

	return nil
}

func (m *mockVPNRepository) CreateVPNUser(
	ctx context.Context,
	userID string,
	userUUID string,
	privateKey string,
	publicKey string,
	shortID string,
	subscriptionToken string,
) (db.VpnUser, error) {
	m.createVPNUserCalls++

	if m.createVPNUserFn != nil {
		return m.createVPNUserFn(
			ctx,
			userID,
			userUUID,
			privateKey,
			publicKey,
			shortID,
			subscriptionToken,
		)
	}

	return db.VpnUser{}, errors.New("CreateVPNUser mock not configured")
}

func (m *mockVPNRepository) SaveVPNConfig(
	ctx context.Context,
	params db.SaveVPNConfigParams,
) (db.VpnConfig, error) {
	m.saveVPNConfigCalls++
	m.lastSaveParams = params

	if m.saveVPNConfigFn != nil {
		return m.saveVPNConfigFn(ctx, params)
	}

	return db.VpnConfig{}, errors.New("SaveVPNConfig mock not configured")
}

func (m *mockVPNRepository) ListVPNConfigs(
	ctx context.Context,
	vpnUserID pgtype.UUID,
) ([]db.VpnConfig, error) {
	return nil, nil
}

func (m *mockVPNRepository) DeleteVPNConfigsByUser(
	ctx context.Context,
	vpnUserID pgtype.UUID,
) error {

	if m.DeleteVPNConfigsByUserFunc != nil {
		return m.DeleteVPNConfigsByUserFunc(
			ctx,
			vpnUserID,
		)
	}

	return nil
}

func (m *mockVPNRepository) DeleteVPNUser(
	ctx context.Context,
	userID pgtype.UUID,
) error {

	if m.DeleteVPNUserFunc != nil {
		return m.DeleteVPNUserFunc(
			ctx,
			userID,
		)
	}

	return nil
}

type mockVPNServerRepository struct {
	server db.VpnServer
	err    error

	calls int
}

func (m *mockVPNServerRepository) GetActive(
	ctx context.Context,
) (db.VpnServer, error) {
	m.calls++
	return m.server, m.err
}

type mockVPNProvisioner struct {
	err error

	calls        int
	lastProtocol string
	lastUUID     string
	lastEmail    string
}

func (m *mockVPNProvisioner) Add(
	ctx context.Context,
	protocol string,
	uuid string,
	email string,
) error {
	m.calls++
	m.lastProtocol = protocol
	m.lastUUID = uuid
	m.lastEmail = email

	return m.err
}

type mockVPNReconciler struct {
	err   error
	calls int
}

func (m *mockVPNReconciler) Sync(ctx context.Context) error {
	m.calls++
	return m.err
}

func (m *mockVPNRepository) CreateVPNDevice(
	ctx context.Context,
	params db.CreateVPNDeviceParams,
) (db.VpnDevice, error) {

	if m.CreateVPNDeviceFunc != nil {
		return m.CreateVPNDeviceFunc(ctx, params)
	}

	return db.VpnDevice{}, nil
}

func (m *mockVPNRepository) ListVPNDevices(
	ctx context.Context,
	id pgtype.UUID,
) ([]db.VpnDevice, error) {

	if m.ListVPNDevicesFunc != nil {
		return m.ListVPNDevicesFunc(ctx, id)
	}

	return nil, nil
}

func (m *mockVPNRepository) RevokeVPNDevice(
	ctx context.Context,
	id pgtype.UUID,
) error {

	if m.RevokeVPNDeviceFunc != nil {
		return m.RevokeVPNDeviceFunc(ctx, id)
	}

	return nil
}

func (m *mockVPNRepository) DeleteVPNDevice(
	ctx context.Context,
	id pgtype.UUID,
) error {

	if m.DeleteVPNDeviceFunc != nil {
		return m.DeleteVPNDeviceFunc(ctx, id)
	}

	return nil
}

func testIdentity() *generator.Identity {
	return &generator.Identity{
		UserUUID:            "11111111-1111-1111-1111-111111111111",
		SubscriptionToken:   "22222222-2222-2222-2222-222222222222",
		RealityPrivateKey:   "private-key",
		RealityPublicKey:    "server-public-key",
		RealityShortID:      "aabbccddeeff0011",
		ShadowsocksPassword: "shadowsocks-password",
	}
}

func testServer() generator.ServerEndpoint {
	return generator.ServerEndpoint{
		Host:       "vpn.example.com",
		Port:       8443,
		PublicKey:  "server-public-key",
		ShortID:    "aabbccddeeff0011",
		ServerName: "vpn.example.com",
	}
}

func testVPNUser() db.VpnUser {
	return db.VpnUser{
		ID:                pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
		UserID:            pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
		Uuid:              "11111111-1111-1111-1111-111111111111",
		PrivateKey:        "private-key",
		PublicKey:         "server-public-key",
		ShortID:           "aabbccddeeff0011",
		SubscriptionToken: "22222222-2222-2222-2222-222222222222",
	}
}

func testDBServer() db.VpnServer {
	return db.VpnServer{
		Host: "vpn.example.com",
		Port: 8443,
	}
}

func TestProvisionCreatesConfigAndSyncsXray(t *testing.T) {
	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},

		getVPNDeviceFn: func(
			ctx context.Context,
			id pgtype.UUID,
			vpnUserID pgtype.UUID,
		) (db.VpnDevice, error) {
			return db.VpnDevice{
				ID:        id,
				VpnUserID: vpnUserID,
				Name:      "test-device",
			}, nil
		},

		saveVPNConfigFn: func(
			ctx context.Context,
			params db.SaveVPNConfigParams,
		) (db.VpnConfig, error) {
			return db.VpnConfig{
				ID:       pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
				Protocol: params.Protocol,
				Config:   "vless://client-config",
			}, nil
		},
	}

	serverRepo := &mockVPNServerRepository{
		server: testDBServer(),
	}

	reconciler := &mockVPNReconciler{}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  &mockVPNProvisioner{},
		reconciler: reconciler,
		users:      &mockVPNUserProvider{},
	}

	resp, err := service.Provision(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		ProvisionRequest{
			DeviceID: testDeviceID,
			Protocol: "vless",
		},
	)

	if err != nil {
		t.Fatalf("Provision() error = %v", err)
	}

	if resp == nil {
		t.Fatal("Provision() returned nil response")
	}

	if resp.Protocol != "vless" {
		t.Fatalf("protocol: want %q, got %q", "vless", resp.Protocol)
	}

	if resp.UUID != testVPNUser().Uuid {
		t.Fatalf("uuid: want %q, got %q", testVPNUser().Uuid, resp.UUID)
	}

	if resp.PublicKey != testVPNUser().PublicKey {
		t.Fatalf("public key: want %q, got %q", testVPNUser().PublicKey, resp.PublicKey)
	}

	if resp.ShortID != testVPNUser().ShortID {
		t.Fatalf("short id: want %q, got %q", testVPNUser().ShortID, resp.ShortID)
	}

	if resp.SubscriptionToken != testVPNUser().SubscriptionToken {
		t.Fatalf(
			"subscription token: want %q, got %q",
			testVPNUser().SubscriptionToken,
			resp.SubscriptionToken,
		)
	}

	if resp.Subscription != "/api/v1/subscription/"+testVPNUser().SubscriptionToken {
		t.Fatalf("subscription url: %q", resp.Subscription)
	}

	if resp.Config == "" {
		t.Fatal("Provision() returned empty config")
	}

	if repo.saveVPNConfigCalls != 1 {
		t.Fatalf("SaveVPNConfig() calls: want 1, got %d", repo.saveVPNConfigCalls)
	}

	if reconciler.calls != 1 {
		t.Fatalf("Sync() calls: want 1, got %d", reconciler.calls)
	}
}

func TestProvisionDefaultsToVLESS(t *testing.T) {
	createdDeviceID, err := parseUUID(testDeviceID)
	if err != nil {
		t.Fatalf("parse test device id: %v", err)
	}

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
		CreateVPNDeviceFunc: func(
			ctx context.Context,
			params db.CreateVPNDeviceParams,
		) (db.VpnDevice, error) {
			if params.Name != "Default device" {
				t.Fatalf("device name: want %q, got %q", "Default device", params.Name)
			}

			if params.Platform != "unknown" {
				t.Fatalf("device platform: want %q, got %q", "unknown", params.Platform)
			}

			return db.VpnDevice{
				ID:        createdDeviceID,
				VpnUserID: params.VpnUserID,
				Name:      params.Name,
				Platform:  params.Platform,
			}, nil
		},
		saveVPNConfigFn: func(
			ctx context.Context,
			params db.SaveVPNConfigParams,
		) (db.VpnConfig, error) {
			if params.DeviceID != createdDeviceID {
				t.Fatalf("device id was not propagated to config")
			}

			return db.VpnConfig{
				ID:       pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
				Protocol: params.Protocol,
				Config:   "vless://client-config",
			}, nil
		},
	}

	service := &Service{
		repo:       repo,
		serverRepo: &mockVPNServerRepository{server: testDBServer()},
		provision:  &mockVPNProvisioner{},
		reconciler: &mockVPNReconciler{},
		users:      &mockVPNUserProvider{},
	}

	_, err = service.Provision(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		ProvisionRequest{
			DeviceID: testDeviceID,
		},
	)

	if err != nil {
		t.Fatalf("Provision() error = %v", err)
	}

	if repo.lastSaveParams.Protocol != "vless" {
		t.Fatalf("protocol: want %q, got %q", "vless", repo.lastSaveParams.Protocol)
	}
}

func TestProvisionRequiresActiveVPNAccess(t *testing.T) {
	repo := &mockVPNRepository{
		getActiveVPNEntitlementFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnEntitlement, error) {
			return db.VpnEntitlement{}, errors.New("not entitled")
		},
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			t.Fatal("GetVPNUser() must not be called without vpn access")
			return db.VpnUser{}, nil
		},
	}

	service := &Service{
		repo: repo,
	}

	_, err := service.Provision(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		ProvisionRequest{
			Protocol: "vless",
		},
	)

	if !errors.Is(err, apperrors.ErrVPNAccessRequired) {
		t.Fatalf("Provision() error: want %v, got %v", apperrors.ErrVPNAccessRequired, err)
	}
}

func TestProvisionEnforcesDeviceLimit(t *testing.T) {
	repo := &mockVPNRepository{
		getActiveVPNEntitlementFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnEntitlement, error) {
			return db.VpnEntitlement{
				MaxDevices: 1,
			}, nil
		},
		countActiveVPNDevicesFn: func(
			ctx context.Context,
			userID string,
		) (int64, error) {
			return 1, nil
		},
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
		CreateVPNDeviceFunc: func(
			context.Context,
			db.CreateVPNDeviceParams,
		) (db.VpnDevice, error) {
			t.Fatal("CreateVPNDevice() must not be called after device limit")
			return db.VpnDevice{}, nil
		},
	}

	service := &Service{
		repo: repo,
	}

	_, err := service.Provision(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		ProvisionRequest{
			Protocol: "vless",
		},
	)

	if !errors.Is(err, apperrors.ErrVPNDeviceLimit) {
		t.Fatalf("Provision() error: want %v, got %v", apperrors.ErrVPNDeviceLimit, err)
	}
}

func TestCreateConfig(t *testing.T) {
	protocols := []string{
		"vless",
		"reality",
		"vmess",
		"trojan",
		"shadowsocks",
	}

	for _, protocol := range protocols {
		t.Run(protocol, func(t *testing.T) {
			repo := &mockVPNRepository{
				getVPNUserFn: func(
					ctx context.Context,
					userID string,
				) (db.VpnUser, error) {
					return db.VpnUser{}, errors.New("vpn user not found")
				},

				getVPNDeviceFn: func(
					ctx context.Context,
					id pgtype.UUID,
					vpnUserID pgtype.UUID,
				) (db.VpnDevice, error) {
					return db.VpnDevice{
						ID:        id,
						VpnUserID: vpnUserID,
						Name:      "test-device",
					}, nil
				},

				createVPNUserFn: func(
					ctx context.Context,
					userID string,
					userUUID string,
					privateKey string,
					publicKey string,
					shortID string,
					subscriptionToken string,
				) (db.VpnUser, error) {
					return testVPNUser(), nil
				},
				saveVPNConfigFn: func(
					ctx context.Context,
					params db.SaveVPNConfigParams,
				) (db.VpnConfig, error) {
					return db.VpnConfig{
						ID:       pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
						Protocol: params.Protocol,
						Config:   "generated-" + params.Protocol,
					}, nil
				},
			}

			serverRepo := &mockVPNServerRepository{
				server: testDBServer(),
			}

			provisioner := &mockVPNProvisioner{}

			service := &Service{
				repo:       repo,
				serverRepo: serverRepo,
				provision:  provisioner,
				users:      &mockVPNUserProvider{},
			}

			resp, err := service.CreateConfig(
				context.Background(),
				"user-id",
				testDeviceID,
				protocol,
			)

			if err != nil {
				t.Fatalf("CreateConfig() error = %v", err)
			}

			if resp == nil {
				t.Fatal("CreateConfig() returned nil response")
			}

			if resp.Protocol != protocol {
				t.Fatalf(
					"unexpected protocol: want %q, got %q",
					protocol,
					resp.Protocol,
				)
			}

			if resp.Config == "" {
				t.Fatal("CreateConfig() returned empty config")
			}

			if serverRepo.calls != 1 {
				t.Fatalf(
					"GetActive() calls: want 1, got %d",
					serverRepo.calls,
				)
			}

			if repo.createVPNUserCalls != 1 {
				t.Fatalf(
					"CreateVPNUser() calls: want 1, got %d",
					repo.createVPNUserCalls,
				)
			}

			if provisioner.calls != 1 {
				t.Fatalf(
					"provision.Add() calls: want 1, got %d",
					provisioner.calls,
				)
			}

			if provisioner.lastProtocol != protocol {
				t.Fatalf(
					"provision protocol: want %q, got %q",
					protocol,
					provisioner.lastProtocol,
				)
			}

			if repo.saveVPNConfigCalls != 1 {
				t.Fatalf(
					"SaveVPNConfig() calls: want 1, got %d",
					repo.saveVPNConfigCalls,
				)
			}

			if repo.lastSaveParams.Protocol != protocol {
				t.Fatalf(
					"saved protocol: want %q, got %q",
					protocol,
					repo.lastSaveParams.Protocol,
				)
			}
		})
	}
}

func TestGenerateVLESS(t *testing.T) {
	identity := testIdentity()
	server := testServer()

	got := generator.GenerateVLESS(identity, server)

	if !strings.HasPrefix(got, "vless://") {
		t.Fatalf("invalid VLESS prefix: %s", got)
	}

	if !strings.Contains(got, identity.UserUUID) {
		t.Fatal("VLESS config does not contain user UUID")
	}

	if !strings.Contains(got, "vpn.example.com:8443") {
		t.Fatal("VLESS config does not contain server endpoint")
	}

	if !strings.Contains(got, "security=reality") {
		t.Fatal("VLESS config does not use Reality")
	}

	if !strings.Contains(got, "flow=xtls-rprx-vision") {
		t.Fatal("VLESS config does not contain expected flow")
	}

	if !strings.Contains(got, "sid="+server.ShortID) {
		t.Fatal("VLESS config does not contain short ID")
	}

	if !strings.Contains(got, "sni=vpn.example.com") {
		t.Fatal("VLESS config does not contain SNI")
	}

	if !strings.Contains(got, "pbk="+url.QueryEscape(server.PublicKey)) {
		t.Fatal("VLESS config does not contain public key")
	}
}

func TestGenerateReality(t *testing.T) {
	identity := testIdentity()
	server := testServer()

	got := generator.GenerateReality(identity, server)

	if !strings.HasPrefix(got, "vless://") {
		t.Fatalf("invalid Reality prefix: %s", got)
	}

	if !strings.Contains(got, identity.UserUUID) {
		t.Fatal("Reality config does not contain user UUID")
	}

	if !strings.Contains(got, "vpn.example.com:8443") {
		t.Fatal("Reality config does not contain server endpoint")
	}

	if !strings.Contains(got, "security=reality") {
		t.Fatal("Reality config does not use Reality security")
	}

	if !strings.Contains(got, "sid="+server.ShortID) {
		t.Fatal("Reality config does not contain short ID")
	}

	if !strings.Contains(got, "sni=vpn.example.com") {
		t.Fatal("Reality config does not contain SNI")
	}
}

func TestGenerateVMess(t *testing.T) {
	identity := testIdentity()
	server := testServer()

	got := generator.GenerateVMess(identity, server)

	if !strings.HasPrefix(got, "vmess://") {
		t.Fatalf("invalid VMess prefix: %s", got)
	}

	raw := strings.TrimPrefix(got, "vmess://")

	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("failed to decode VMess config: %v", err)
	}

	var cfg map[string]string

	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("failed to parse VMess JSON: %v", err)
	}

	if cfg["v"] != "2" {
		t.Fatalf("unexpected VMess version: %s", cfg["v"])
	}

	if cfg["add"] != server.Host {
		t.Fatalf("unexpected VMess host: %s", cfg["add"])
	}

	if cfg["port"] != "8443" {
		t.Fatalf("unexpected VMess port: %s", cfg["port"])
	}

	if cfg["id"] != identity.UserUUID {
		t.Fatalf("unexpected VMess UUID: %s", cfg["id"])
	}

	if cfg["net"] != "tcp" {
		t.Fatalf("unexpected VMess network: %s", cfg["net"])
	}

	if cfg["tls"] != "tls" {
		t.Fatalf("unexpected VMess TLS: %s", cfg["tls"])
	}
}

func TestGenerateTrojan(t *testing.T) {
	identity := testIdentity()
	server := testServer()

	got := generator.GenerateTrojan(identity, server)

	if !strings.HasPrefix(got, "trojan://") {
		t.Fatalf("invalid Trojan prefix: %s", got)
	}

	if !strings.Contains(got, identity.UserUUID) {
		t.Fatal("Trojan config does not contain UUID")
	}

	if !strings.Contains(got, "vpn.example.com:8443") {
		t.Fatal("Trojan config does not contain server endpoint")
	}

	if !strings.Contains(got, "security=tls") {
		t.Fatal("Trojan config does not use TLS")
	}

	if !strings.Contains(got, "sni=vpn.example.com") {
		t.Fatal("Trojan config does not contain SNI")
	}
}

func TestGenerateShadowsocks(t *testing.T) {
	identity := testIdentity()
	server := testServer()

	got := generator.GenerateShadowsocks(identity, server)

	if !strings.HasPrefix(got, "ss://") {
		t.Fatalf("invalid Shadowsocks prefix: %s", got)
	}

	if !strings.Contains(got, "chacha20-ietf-poly1305") {
		t.Fatal("Shadowsocks config does not contain expected method")
	}

	if !strings.Contains(got, identity.ShadowsocksPassword) {
		t.Fatal("Shadowsocks config does not contain password")
	}

	if !strings.Contains(got, "vpn.example.com:8443") {
		t.Fatal("Shadowsocks config does not contain server endpoint")
	}
}

func TestGenerateSubscription(t *testing.T) {
	got := generator.GenerateSubscription(
		"vless://test",
		"",
		"vmess://test",
		"",
		"ss://test",
	)

	want := "vless://test\nvmess://test\nss://test"

	if got != want {
		t.Fatalf("unexpected subscription:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestGenerateSubscriptionBase64(t *testing.T) {
	got := generator.GenerateSubscriptionBase64(
		"vless://test",
		"",
		"vmess://test",
		"",
		"ss://test",
	)

	decoded, err := base64.StdEncoding.DecodeString(got)
	if err != nil {
		t.Fatalf("failed to decode subscription: %v", err)
	}

	want := "vless://test\nvmess://test\nss://test"

	if string(decoded) != want {
		t.Fatalf("unexpected decoded subscription:\nwant: %q\ngot:  %q", want, string(decoded))
	}
}

func TestCreateConfigExistingVPNUser(t *testing.T) {
	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},

		getVPNDeviceFn: func(
			ctx context.Context,
			id pgtype.UUID,
			vpnUserID pgtype.UUID,
		) (db.VpnDevice, error) {
			return db.VpnDevice{
				ID:        id,
				VpnUserID: vpnUserID,
				Name:      "test-device",
			}, nil
		},

		saveVPNConfigFn: func(
			ctx context.Context,
			params db.SaveVPNConfigParams,
		) (db.VpnConfig, error) {
			return db.VpnConfig{
				ID:       pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
				Protocol: params.Protocol,
				Config:   "existing-user-config",
			}, nil
		},
	}

	serverRepo := &mockVPNServerRepository{
		server: testDBServer(),
	}

	provisioner := &mockVPNProvisioner{}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  provisioner,
		users:      &mockVPNUserProvider{},
	}

	resp, err := service.CreateConfig(
		context.Background(),
		"user-id",
		testDeviceID,
		"vless",
	)

	if err != nil {
		t.Fatalf("CreateConfig() error = %v", err)
	}

	if resp == nil {
		t.Fatal("CreateConfig() returned nil response")
	}

	if repo.createVPNUserCalls != 0 {
		t.Fatalf(
			"CreateVPNUser() calls: want 0, got %d",
			repo.createVPNUserCalls,
		)
	}

	if provisioner.calls != 0 {
		t.Fatalf(
			"provision.Add() calls: want 0, got %d",
			provisioner.calls,
		)
	}

	if repo.saveVPNConfigCalls != 1 {
		t.Fatalf(
			"SaveVPNConfig() calls: want 1, got %d",
			repo.saveVPNConfigCalls,
		)
	}
}

func TestCreateConfigGetActiveServerError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
	}

	serverRepo := &mockVPNServerRepository{
		err: expectedErr,
	}

	provisioner := &mockVPNProvisioner{}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  provisioner,
		users:      &mockVPNUserProvider{},
	}

	_, err := service.CreateConfig(
		context.Background(),
		"user-id",
		testDeviceID,
		"vless",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected GetActive() error %v, got %v",
			expectedErr,
			err,
		)
	}

	if provisioner.calls != 0 {
		t.Fatalf(
			"provision.Add() calls: want 0, got %d",
			provisioner.calls,
		)
	}

	if repo.saveVPNConfigCalls != 0 {
		t.Fatalf(
			"SaveVPNConfig() calls: want 0, got %d",
			repo.saveVPNConfigCalls,
		)
	}
}

func TestCreateConfigProvisionError(t *testing.T) {
	expectedErr := errors.New("xray unavailable")

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return db.VpnUser{}, errors.New("vpn user not found")
		},
		createVPNUserFn: func(
			ctx context.Context,
			userID string,
			userUUID string,
			privateKey string,
			publicKey string,
			shortID string,
			subscriptionToken string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
		saveVPNConfigFn: func(
			ctx context.Context,
			params db.SaveVPNConfigParams,
		) (db.VpnConfig, error) {
			t.Fatal("SaveVPNConfig() must not be called after provision failure")
			return db.VpnConfig{}, nil
		},
	}

	serverRepo := &mockVPNServerRepository{
		server: testDBServer(),
	}

	provisioner := &mockVPNProvisioner{
		err: expectedErr,
	}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  provisioner,
		users:      &mockVPNUserProvider{},
	}

	_, err := service.CreateConfig(
		context.Background(),
		"user-id",
		testDeviceID,
		"vless",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected provision error %v, got %v",
			expectedErr,
			err,
		)
	}

	if provisioner.calls != 1 {
		t.Fatalf(
			"provision.Add() calls: want 1, got %d",
			provisioner.calls,
		)
	}

	if repo.saveVPNConfigCalls != 0 {
		t.Fatalf(
			"SaveVPNConfig() calls: want 0, got %d",
			repo.saveVPNConfigCalls,
		)
	}
}

func TestCreateConfigCreateVPNUserError(t *testing.T) {
	expectedErr := errors.New("failed to create vpn user")

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return db.VpnUser{}, errors.New("vpn user not found")
		},
		createVPNUserFn: func(
			ctx context.Context,
			userID string,
			userUUID string,
			privateKey string,
			publicKey string,
			shortID string,
			subscriptionToken string,
		) (db.VpnUser, error) {
			return db.VpnUser{}, expectedErr
		},
	}

	serverRepo := &mockVPNServerRepository{
		server: testDBServer(),
	}

	provisioner := &mockVPNProvisioner{}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  provisioner,
		users:      &mockVPNUserProvider{},
	}

	_, err := service.CreateConfig(
		context.Background(),
		"user-id",
		testDeviceID,
		"vless",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected CreateVPNUser error %v, got %v",
			expectedErr,
			err,
		)
	}

	if repo.createVPNUserCalls != 1 {
		t.Fatalf(
			"CreateVPNUser() calls: want 1, got %d",
			repo.createVPNUserCalls,
		)
	}

	if provisioner.calls != 0 {
		t.Fatalf(
			"provision.Add() calls: want 0, got %d",
			provisioner.calls,
		)
	}

	if repo.saveVPNConfigCalls != 0 {
		t.Fatalf(
			"SaveVPNConfig() calls: want 0, got %d",
			repo.saveVPNConfigCalls,
		)
	}
}

func TestCreateConfigSaveVPNConfigError(t *testing.T) {
	expectedErr := errors.New("failed to save vpn config")

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return db.VpnUser{}, errors.New("vpn user not found")
		},
		createVPNUserFn: func(
			ctx context.Context,
			userID string,
			userUUID string,
			privateKey string,
			publicKey string,
			shortID string,
			subscriptionToken string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
		saveVPNConfigFn: func(
			ctx context.Context,
			params db.SaveVPNConfigParams,
		) (db.VpnConfig, error) {
			return db.VpnConfig{}, expectedErr
		},
	}
	serverRepo := &mockVPNServerRepository{
		server: testDBServer(),
	}

	provisioner := &mockVPNProvisioner{}

	service := &Service{
		repo:       repo,
		serverRepo: serverRepo,
		provision:  provisioner,
		users:      &mockVPNUserProvider{},
	}

	_, err := service.CreateConfig(
		context.Background(),
		"user-id",
		testDeviceID,
		"vless",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected SaveVPNConfig error %v, got %v",
			expectedErr,
			err,
		)
	}

	if provisioner.calls != 1 {
		t.Fatalf(
			"provision.Add() calls: want 1, got %d",
			provisioner.calls,
		)
	}

	if repo.saveVPNConfigCalls != 1 {
		t.Fatalf(
			"SaveVPNConfig() calls: want 1, got %d",
			repo.saveVPNConfigCalls,
		)
	}
}

func TestRevokeDevice(t *testing.T) {

	called := false

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},

		getVPNDeviceFn: func(
			ctx context.Context,
			id pgtype.UUID,
			vpnUserID pgtype.UUID,
		) (db.VpnDevice, error) {

			return db.VpnDevice{
				ID:        id,
				VpnUserID: vpnUserID,
			}, nil
		},

		RevokeVPNDeviceFunc: func(
			ctx context.Context,
			id pgtype.UUID,
		) error {
			called = true
			return nil
		},
	}

	reconciler := &mockVPNReconciler{}

	service := &Service{
		repo:       repo,
		reconciler: reconciler,
	}

	err := service.RevokeDevice(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		testDeviceID,
	)

	if err != nil {
		t.Fatalf(
			"RevokeDevice() error = %v",
			err,
		)
	}

	if !called {
		t.Fatal(
			"RevokeVPNDevice() was not called",
		)
	}

	if reconciler.calls != 1 {
		t.Fatalf("Sync() calls: want 1, got %d", reconciler.calls)
	}
}

func TestDeleteDeviceRemovesConfigs(t *testing.T) {

	configDeleted := false
	deviceDeleted := false

	repo := &mockVPNRepository{

		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},

		ListVPNDevicesFunc: func(
			ctx context.Context,
			id pgtype.UUID,
		) ([]db.VpnDevice, error) {

			return []db.VpnDevice{
				{
					ID: pgtype.UUID{
						Bytes: [16]byte{3},
						Valid: true,
					},
				},
			}, nil
		},

		DeleteVPNConfigsByDeviceFunc: func(
			ctx context.Context,
			id pgtype.UUID,
		) error {

			configDeleted = true
			return nil
		},

		DeleteVPNDeviceFunc: func(
			ctx context.Context,
			id pgtype.UUID,
		) error {

			deviceDeleted = true
			return nil
		},
	}

	reconciler := &mockVPNReconciler{}

	service := &Service{
		repo:       repo,
		reconciler: reconciler,
	}

	err := service.DeleteDevice(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
		"03000000-0000-0000-0000-000000000000",
	)

	if err != nil {
		t.Fatalf("DeleteDevice() error = %v", err)
	}

	if !configDeleted {
		t.Fatal("vpn configs were not deleted")
	}

	if !deviceDeleted {
		t.Fatal("device was not deleted")
	}

	if reconciler.calls != 1 {
		t.Fatalf("Sync() calls: want 1, got %d", reconciler.calls)
	}
}

func TestDeleteAccountSyncsXray(t *testing.T) {
	configsDeleted := false
	userDeleted := false

	repo := &mockVPNRepository{
		getVPNUserFn: func(
			ctx context.Context,
			userID string,
		) (db.VpnUser, error) {
			return testVPNUser(), nil
		},
		DeleteVPNConfigsByUserFunc: func(
			ctx context.Context,
			vpnUserID pgtype.UUID,
		) error {
			configsDeleted = true
			return nil
		},
		DeleteVPNUserFunc: func(
			ctx context.Context,
			userID pgtype.UUID,
		) error {
			userDeleted = true
			return nil
		},
	}

	reconciler := &mockVPNReconciler{}

	service := &Service{
		repo:       repo,
		reconciler: reconciler,
	}

	err := service.DeleteAccount(
		context.Background(),
		"11111111-1111-1111-1111-111111111111",
	)

	if err != nil {
		t.Fatalf("DeleteAccount() error = %v", err)
	}

	if !configsDeleted {
		t.Fatal("vpn configs were not deleted")
	}

	if !userDeleted {
		t.Fatal("vpn user was not deleted")
	}

	if reconciler.calls != 1 {
		t.Fatalf("Sync() calls: want 1, got %d", reconciler.calls)
	}
}
