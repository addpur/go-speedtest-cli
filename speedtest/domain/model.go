package domain

type ServerInfo struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	Name     string `json:"name"`
	Country  string `json:"country"`
	Sponsor  string `json:"sponsor"`
	Distance interface{} `json:"distance"`
}

type TestResult struct {
	Type        string  `json:"type"`
	Timestamp   string  `json:"timestamp"`
	PingLatency float64 `json:"ping_latency"`
	PingJitter  float64 `json:"ping_jitter"`
	DownloadBps float64 `json:"download_bps"`
	UploadBps   float64 `json:"upload_bps"`
	PacketLoss  float64 `json:"packet_loss"`
	ISP         string  `json:"isp"`
	ServerID    string  `json:"server_id"`
	ServerName  string  `json:"server_name"`
	ServerLoc   string  `json:"server_location"`
	ResultURL   string  `json:"result_url"`
	CookieValid bool    `json:"cookie_valid"`
}
