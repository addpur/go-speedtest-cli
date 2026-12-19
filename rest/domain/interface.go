package domain

import "speedtest-web/speedtest/domain"

type RestService interface {
	Health() string
	ListServers() ([]domain.ServerInfo, error)
	Speedtest(serverID, format string) ([]byte, error)
}
