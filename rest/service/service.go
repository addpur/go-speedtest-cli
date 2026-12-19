package service

import (
	restdomain "speedtest-web/rest/domain"
	"speedtest-web/speedtest/domain"
	speedtestService "speedtest-web/speedtest/service"
)

type RestService struct {
	svc domain.SpeedtestService
}

func NewRestService(svc domain.SpeedtestService) (restdomain.RestService, error) {
	return &RestService{svc: svc}, nil
}

func (r *RestService) Health() string {
	return "OK"
}

func (r *RestService) ListServers() ([]domain.ServerInfo, error) {
	return speedtestService.FetchServers()
}

func (r *RestService) Speedtest(serverID, format string) ([]byte, error) {
	result, err := r.svc.Run(serverID)
	if err != nil {
		return nil, err
	}
	return r.svc.FormatResult(result, format, 2, "Mbps", true)
}
