package generator

type ServerEndpoint struct {
	Host       string
	Port       int
	PublicKey  string
	ShortID    string
	ServerName string
}

func (s ServerEndpoint) RealityServerName() string {
	if s.ServerName != "" {
		return s.ServerName
	}

	return "www.cloudflare.com"
}
