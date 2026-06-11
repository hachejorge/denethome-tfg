module denethome

go 1.24

require (
	github.com/VirusTotal/vt-go v1.1.0
	github.com/google/gopacket v1.1.19
	golang.org/x/time v0.11.0
)

require github.com/thedevsaddam/gojsonq/v2 v2.5.2 // indirect

require (
	github.com/joho/godotenv v1.5.1
	github.com/mattn/go-sqlite3 v1.14.34
	golang.org/x/sys v0.0.0-20190412213103-97732733099d // indirect
)

require (
	github.com/gorilla/websocket v1.5.3
	neutrino_api_client_go v0.0.0
)

replace neutrino_api_client_go => ./libs/neutrino-api-client-go
