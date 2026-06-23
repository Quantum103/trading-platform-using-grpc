module auth

go 1.25.0

require (
	github.com/Quantum103/trading-platform-using-grpc v0.0.1
	github.com/ilyakaznacheev/cleanenv v1.5.0
)

require filippo.io/edwards25519 v1.2.0 // indirect

require (
	github.com/BurntSushi/toml v1.2.1 // indirect
	github.com/go-sql-driver/mysql v1.10.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/golang-migrate/migrate/v4 v4.19.1
	github.com/joho/godotenv v1.5.1 // indirect
	golang.org/x/crypto v0.53.0
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sys v0.46.0 // indirect
	golang.org/x/text v0.38.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260226221140-a57be14db171 // indirect
	google.golang.org/grpc v1.81.1
	google.golang.org/protobuf v1.36.11 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	olympos.io/encoding/edn v0.0.0-20201019073823-d3554ca0b0a3 // indirect
)

replace github.com/Quantum103/trading-platform-using-grpc => ../proto
