module github.com/0TrustCloud/moderation

go 1.25.10

require (
	github.com/0TrustCloud/guikit v1.1.3
	github.com/0TrustCloud/ultimate_db v1.3.5
)

require github.com/gorilla/websocket v1.5.3 // indirect

replace (
	github.com/0TrustCloud/guikit => ../guikit
	github.com/0TrustCloud/ultimate_db => ../ultimate_db
)
